package probe

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"os/exec"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	bypassCache = 0x8 // DNS_QUERY_BYPASS_CACHE

	freeRecordList = 1 // DnsFreeRecordList

	noSuchName = windows.Errno(9003) // DNS_ERROR_RCODE_NAME_ERROR
	noRecords  = windows.Errno(9501) // DNS_INFO_NO_RECORDS
)

// lookupOnNetwork skips the Windows DNS cache, which can still hold answers
// from the time the tunnel was on.
func lookupOnNetwork(ctx context.Context, host string) ([]netip.Addr, error) {
	type answer struct {
		addresses []netip.Addr
		err       error
	}
	done := make(chan answer, 1)
	go func() {
		addresses, err := query(host)
		done <- answer{addresses, err}
	}()
	select {
	case a := <-done:
		return a.addresses, a.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func query(host string) ([]netip.Addr, error) {
	var records *windows.DNSRecord
	err := windows.DnsQuery(host, windows.DNS_TYPE_A, bypassCache, nil, &records, nil)
	if errors.Is(err, noSuchName) || errors.Is(err, noRecords) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer windows.DnsRecordListFree(records, freeRecordList)
	var addresses []netip.Addr
	for record := records; record != nil; record = record.Next {
		if record.Type == windows.DNS_TYPE_A {
			addresses = append(addresses, netip.AddrFrom4(*(*[4]byte)(unsafe.Pointer(&record.Data[0]))))
		}
	}
	return addresses, nil
}

// hideWindow keeps a console window from opening when wirecord has none itself.
func hideWindow(command *exec.Cmd) {
	command.SysProcAttr = &windows.SysProcAttr{HideWindow: true}
}

// FlushDNS empties the Windows DNS cache. A wrong answer from before the
// tunnel would otherwise block Discord until it expires. It needs administrator
// rights.
func FlushDNS() error {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	command := exec.Command(filepath.Join(system, "ipconfig.exe"), "/flushdns")
	hideWindow(command)
	if err := command.Run(); err != nil {
		return fmt.Errorf("clear the DNS cache: %w", err)
	}
	return nil
}

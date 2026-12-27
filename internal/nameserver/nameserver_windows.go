package nameserver

import (
	"errors"
	"fmt"
	"slices"

	"golang.org/x/sys/windows/registry"
)

const (
	// rules is where Add-DnsClientNrptRule keeps its rules. The name of ours is
	// fixed, so there is never more than one.
	rules    = `SYSTEM\CurrentControlSet\Services\Dnscache\Parameters\DnsPolicyConfig`
	ruleName = `{5B0F2C6E-3C0B-4B57-9E0E-7D1C5A1E6D42}`

	ruleVersion      = 2
	useTheseServers  = 8
	ruleDescription  = "Sends the DNS queries for Discord through the wirecord tunnel."
	valueNames       = "Name"
	valueServers     = "GenericDNSServers"
	valueOptions     = "ConfigOptions"
	valueVersion     = "Version"
	valueDescription = "Comment"
)

// servers are reached through the default route, which is in the tunnel.
const servers = "1.1.1.1;1.0.0.1"

// domains are the ones the Discord app uses.
var domains = []string{
	"discord.com",
	"discord.gg",
	"discord.media",
	"discord.dev",
	"discord.gift",
	"discord.gifts",
	"discord.co",
	"discord.new",
	"discord.tools",
	"discordapp.com",
	"discordapp.net",
	"discordcdn.com",
	"discordsays.com",
	"discordactivities.com",
	"discord-activities.com",
	"discordstatus.com",
	"dis.gd",
}

// names has each domain twice: Windows takes a name with a dot in front for
// everything below it.
func names() []string {
	var all []string
	for _, domain := range domains {
		all = append(all, domain, "."+domain)
	}
	return all
}

// Set adds or removes the rule and reports whether that changed anything.
// Windows notices the change by itself. It needs administrator rights.
func Set(on bool) (changed bool, err error) { return set(rules, on) }

func set(parent string, on bool) (changed bool, err error) {
	path := parent + `\` + ruleName
	if on {
		if isComplete(path) {
			return false, nil
		}
		return true, add(path)
	}
	err = registry.DeleteKey(registry.LOCAL_MACHINE, path)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("remove the DNS rule for Discord: %w", err)
	}
	return true, nil
}

func isComplete(path string) bool {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	saved, _, namesErr := key.GetStringsValue(valueNames)
	address, _, serversErr := key.GetStringValue(valueServers)
	options, _, optionsErr := key.GetIntegerValue(valueOptions)
	return errors.Join(namesErr, serversErr, optionsErr) == nil &&
		slices.Equal(saved, names()) && address == servers && options == useTheseServers
}

func add(path string) error {
	key, _, err := registry.CreateKey(registry.LOCAL_MACHINE, path, registry.SET_VALUE)
	if err == nil {
		defer key.Close()
		err = errors.Join(
			key.SetDWordValue(valueVersion, ruleVersion),
			key.SetStringsValue(valueNames, names()),
			key.SetStringValue(valueServers, servers),
			key.SetStringValue(valueDescription, ruleDescription),
			key.SetDWordValue(valueOptions, useTheseServers),
		)
	}
	if err != nil {
		return fmt.Errorf("add the DNS rule for Discord: %w", err)
	}
	return nil
}

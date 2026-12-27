package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"wirecord/internal/discord"
	"wirecord/internal/i18n"
	"wirecord/internal/store"
	"wirecord/internal/warp"
)

// explain turns an error into a message that says what the user can do.
func (a *app) explain(err error) string {
	var (
		rejected  *warp.RejectedError
		network   *warp.NetworkError
		untrusted *store.UntrustedFolderError
		path      *discord.PathError
	)
	switch {
	case errors.Is(err, warp.ErrTermsDeclined):
		return a.lang.Text(i18n.TermsDeclined)
	case errors.As(err, &rejected) && rejected.Status == 0:
		return a.lang.Text(i18n.WarpUnexpected)
	case errors.As(err, &rejected):
		return a.lang.Text(i18n.WarpRejected, rejected.Status)
	case errors.As(err, &network):
		return a.lang.Text(i18n.WarpOffline, network.Err)
	case errors.As(err, &untrusted):
		return a.lang.Text(i18n.FolderUntrusted, untrusted.Path)
	case errors.As(err, &path):
		return a.lang.Text(i18n.ProfileComma, path.Path)
	}
	return err.Error()
}

// acceptTerms shows Cloudflare's terms and returns true only for a clear yes.
func (a *app) acceptTerms() (bool, error) {
	fmt.Fprint(a.out, a.lang.Text(i18n.TermsQuestion, warp.TermsURL))
	line, err := bufio.NewReader(a.in).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	return slices.Contains([]string{"y", "yes", "e", "evet"}, answer), nil
}

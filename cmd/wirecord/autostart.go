package main

import "errors"

// setAutostart changes whether wirecord starts with the computer.
func setAutostart(on bool) func(*app, []string) error {
	return func(a *app, _ []string) error {
		release, err := a.lock()
		if err != nil {
			return err
		}
		defer release()
		if _, err := a.ownService(); err != nil {
			return err
		}
		before, err := a.computer.ReadState()
		if err != nil {
			return errNotInstalled
		}
		state := before
		state.ManualStart = !on
		if err := a.computer.WriteState(state); err != nil {
			return err
		}
		if err := a.computer.SetAutomaticStart(on); err != nil {
			return errors.Join(err, a.computer.WriteState(before))
		}
		return nil
	}
}

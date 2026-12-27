package tray

// Run shows the icon until work returns or Windows ends the session. show may be
// called from work.
func Run(labels Labels, events chan<- Event, work func(show func(Look))) error {
	w, err := openWindow(labels, events)
	if err != nil {
		return err
	}
	finished := make(chan struct{})
	go func() {
		work(w.show)
		w.finish()
		close(finished)
	}()
	select {
	case <-finished:
	case <-w.done:
	}
	return nil
}

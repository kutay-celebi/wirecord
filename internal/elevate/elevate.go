package elevate

import "errors"

// Command is the hidden wirecord command that the process with administrator
// rights runs. Its first argument is the channel, the rest is given to Run.
const Command = "run-elevated"

// ErrDeclined means the user did not give administrator rights.
var ErrDeclined = errors.New("administrator rights were not given")

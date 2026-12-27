// Package desktop connects wirecord to the Windows desktop: how it was opened,
// its Start menu shortcut and its entries in the lists of installed apps and
// startup apps.
package desktop

// RemoveCommand is the hidden wirecord command behind the list of installed apps.
const RemoveCommand = "remove-window"

// LogonCommand is the hidden wirecord command that Windows runs when a user
// signs in.
const LogonCommand = "tray-logon"

// ownConsoleBuild is the first Windows that opens no console window for
// wirecord, because it knows the consoleAllocationPolicy of the manifest.
const ownConsoleBuild = 26100

// openedOutsideTerminal tells a double click from a command in a terminal.
// consoleProcesses counts the processes in the console, with this one.
func openedOutsideTerminal(consoleProcesses int, redirected bool, build uint32) bool {
	if redirected {
		return false
	}
	// Older versions open a new console for a double click. On newer ones a
	// console with only this process belongs to a terminal, such as WSL.
	return consoleProcesses == 0 || consoleProcesses == 1 && build < ownConsoleBuild
}

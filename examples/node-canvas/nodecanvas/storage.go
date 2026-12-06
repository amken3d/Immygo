package nodecanvas

// storageMessage is the status line shown after Save or Load fails to
// write or read the graph file. In the browser (goos "js") there is no
// file system to use, whatever the error says, so it says that instead.
func storageMessage(op string, err error, goos string) string {
	if goos == "js" {
		if op == "load" {
			return "Loading isn't available in the browser"
		}
		return "Saving isn't available in the browser"
	}
	return op + ": " + err.Error()
}

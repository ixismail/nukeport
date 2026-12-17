package nuker

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/ixismail/nukeport/internal/colors"
)

func nukeWindows(port string, assumeYes bool) Result {

	// List every active connection with its owning PID using the Windows 'netstat' command.
	// We filter the output ourselves instead of piping it through 'findstr', because
	// 'findstr :80' is a substring match that also hits ports like 8080 and 8000.
	cmd := exec.Command("netstat", "-ano")
	output, err := cmd.Output()

	if err != nil {
		fmt.Printf("%s[ERROR]%s Could not run netstat to look up port %s: %v\n", colors.Red, colors.Reset, port, err)
		return Failed
	}

	return stopWindowsListeners(string(output), port, assumeYes, askForConfirmation, stopWindowsPID)
}

func stopWindowsListeners(output, port string, assumeYes bool, confirm func(string, string, bool) bool, stop func(string) Result) Result {
	pids := findListeningPIDs(output, port)

	if len(pids) == 0 {
		return notFound(port)
	}

	if !confirm(port, strings.Join(pids, ", "), assumeYes) {
		return cancelled()
	}

	result := Killed
	for _, pid := range pids {
		if stop(pid) != Killed {
			result = Failed
		}
	}
	return result
}

// findListeningPIDs returns the unique PIDs listening on exactly the given port.
//
// A Windows netstat TCP line looks like:
//
//	TCP    0.0.0.0:8080           0.0.0.0:0              LISTENING       1234
//	TCP    [::]:8080              [::]:0                 LISTENING       1234
//
// so the fields are: protocol, local address, foreign address, state, PID.
func findListeningPIDs(netstatOutput string, port string) []string {
	var pids []string
	seen := make(map[string]bool)
	for _, line := range strings.Split(netstatOutput, "\n") {
		fields := strings.Fields(line)

		// Only TCP lines have a state column, and we only want the process that is actively "LISTENING"
		if len(fields) != 5 || fields[0] != "TCP" || fields[3] != "LISTENING" {
			continue
		}

		// The port is everything after the last ':' in the local address.
		// Using the last ':' also handles IPv6 addresses such as [::]:8080.
		localAddress := fields[1]
		separator := strings.LastIndex(localAddress, ":")
		if separator == -1 {
			continue
		}

		// Compare the whole port number, so 80 never matches 8080 or 8000
		pid := fields[4]
		if localAddress[separator+1:] == port && !seen[pid] {
			seen[pid] = true
			pids = append(pids, pid)
		}
	}

	return pids
}

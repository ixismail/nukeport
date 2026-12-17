package nuker

import (
	"slices"
	"testing"
)

func TestStopWindowsListeners(t *testing.T) {
	output := readFixture(t, "netstat_windows_shared_port.txt")
	tests := []struct {
		name       string
		port       string
		confirm    bool
		firstFails bool
		wantResult Result
		wantPrompt []string
		wantStops  []string
	}{
		{"stops both distinct owners", "3000", true, false, Killed, []string{"12740, 6308"}, []string{"12740", "6308"}},
		{"continues after a stop fails", "3000", true, true, Failed, []string{"12740, 6308"}, []string{"12740", "6308"}},
		{"cancel stops neither owner", "3000", false, false, Cancelled, []string{"12740, 6308"}, nil},
		{"no listener", "9999", true, false, NotFound, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var prompts, stopped []string
			got := stopWindowsListeners(output, tt.port, false, func(port, pids string, assumeYes bool) bool {
				if port != tt.port || assumeYes {
					t.Errorf("confirmation for port %s with --yes=%v", port, assumeYes)
				}
				prompts = append(prompts, pids)
				return tt.confirm
			}, func(pid string) Result {
				stopped = append(stopped, pid)
				if tt.firstFails && pid == "12740" {
					return Failed
				}
				return Killed
			})
			if got != tt.wantResult || !slices.Equal(prompts, tt.wantPrompt) || !slices.Equal(stopped, tt.wantStops) {
				t.Errorf("result %v, prompts %v, stops %v; want %v, %v, %v", got, prompts, stopped, tt.wantResult, tt.wantPrompt, tt.wantStops)
			}
		})
	}
}

// Sample 'netstat -ano' output with ports that share a prefix (80, 8000, 8080),
// an IPv6 listener, an established connection and a UDP line.
const sampleNetstat = `
Active Connections

  Proto  Local Address          Foreign Address        State           PID
  TCP    0.0.0.0:135            0.0.0.0:0              LISTENING       1824
  TCP    0.0.0.0:8000           0.0.0.0:0              LISTENING       2000
  TCP    127.0.0.1:8080         0.0.0.0:0              LISTENING       8080
  TCP    127.0.0.1:52100        127.0.0.1:80           ESTABLISHED     5210
  TCP    [::]:3000              [::]:0                 LISTENING       3000
  UDP    0.0.0.0:80             *:*                                    9999
`

func TestFindListeningPIDs(t *testing.T) {
	tests := []struct {
		name string
		port string
		want []string
	}{
		{"exact IPv4 match", "8080", []string{"8080"}},
		{"exact match among shared prefixes", "8000", []string{"2000"}},
		{"prefix of other ports does not match", "80", nil},
		{"suffix of another port does not match", "35", nil},
		{"IPv6 listener", "3000", []string{"3000"}},
		{"foreign address port is ignored", "52100", nil},
		{"port with no listener", "9999", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := findListeningPIDs(sampleNetstat, tt.port); !slices.Equal(got, tt.want) {
				t.Errorf("findListeningPIDs(port %q) = %q, want %q", tt.port, got, tt.want)
			}
		})
	}
}

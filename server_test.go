package pkg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opencharly/sdk/plugintest"
	pb "github.com/opencharly/spec/proto"
)

type check = map[string]any

// tools leaves the venue its shell and sed, and gives it these package tools alone.
func tools(t *testing.T, scripts map[string]string) {
	t.Helper()
	bin := t.TempDir()
	for name, body := range scripts {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"bash", "sed"} {
		if err := os.Symlink(filepath.Join("/usr/bin", name), filepath.Join(bin, name)); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
}

func ask(t *testing.T, plugin pb.CharlyClient, name string, input, with check) (said string, passed bool, failed string) {
	t.Helper()
	asked := check{"name": name, "present": true}
	for k, v := range input {
		asked[k] = v
	}
	seen, failed := plugintest.Check(t.Context(), t, plugin, "package", asked, with)
	return seen.Stdout + seen.Stderr, seen.ExitStatus == 0, failed
}

// These are what the tools print on Fedora, Debian and Arch, as far as the checks below need it.
var systems = map[string]map[string]string{
	"fedora": {"rpm": `[ "$*" = "-qa --qf %{NAME} %{EVR}\\n" ] && printf '%s\n' 'bash 5.3.15-2.fc45' 'shadow-utils 2:4.20.5-1.fc45' 'kernel 7.3.1-1.fc45' 'kernel 7.3.6-1.fc45' 'valkey 9.0.1-1.fc45'`},
	"debian": {"dpkg-query": `printf '%s\n' 'installed bash 5.2.37-2' 'config-files redis 5:8.0.2-3' 'installed g++ 4:14.2.0-1'`},
	"arch": {
		"pacman": `echo "warning: database file for 'core' does not exist" >&2; printf '%s\n' 'bash 5.3.20-1' 'redis 8.4.0-1'`,
		"rpm":    `echo 'error: cannot open Packages database in /var/lib/rpm' >&2; exit 1`,
	},
}

func TestThePackagesOfEachSystemAreSeen(t *testing.T) {
	venue := plugintest.NewVenue("")
	plugin := plugintest.Start(t, "./cmd/serve", venue)
	type trial struct {
		name  string
		input check
		want  string // "" passes, and any other text is what the failed check says
	}
	for system, trials := range map[string][]trial{
		"fedora": {
			{"bash", check{"version": check{"equals": "5.3.15-2.fc45"}}, ""},
			{"bash", check{"version": check{"matches": "^6"}}, "bash is installed: 5.3.15-2.fc45: version: "},
			{"bash", check{"present": false}, "bash is installed"},
			{"bas", check{}, "bas is not installed"},
			{"kernel", check{"version": check{"contains": "7.3.6"}}, ""},
			{"kernel", check{"version": check{"not": check{"contains": "7.3.1"}}}, "7.3.1-1.fc45, 7.3.6-1.fc45: version: "},
			{"redis", check{"present": false}, ""},
			{"redis", check{"package_map": check{"fedora": "valkey"}}, ""},
			{"redis", check{"package_map": check{"debian": "valkey"}}, "redis is not installed"},
			{"redis", check{"package_map": check{"rhel": "bash", "fedora": "valkey"}, "version": check{"matches": "^9"}}, ""},
		},
		"debian": {
			{"g++", check{"version": check{"equals": "4:14.2.0-1"}}, ""},
			{"redis", check{}, "redis is not installed"}, // only its configuration is left
		},
		"arch": {
			{"redis", check{"version": check{"matches": "^8"}}, ""},
			{"sh", check{}, "sh is not installed"}, // bash provides it
		},
	} {
		t.Run(system, func(t *testing.T) {
			tools(t, systems[system])
			for _, c := range trials {
				said, passed, failed := ask(t, plugin, c.name, c.input, check{"os": []string{system, "rhel"}, "run_as": "daemon"})
				if failed != "" || passed != (c.want == "") || !strings.Contains(said, c.want) {
					t.Errorf("%s %v: %q, error %q; want %q", c.name, c.input, said, failed, c.want)
				}
				if asked := venue.Asked(); len(asked) != 1 || asked[0].Run_as != "daemon" || asked[0].Identity != "" {
					t.Errorf("the venue was asked for %+v, want one command as daemon in the check's own venue", asked)
				}
			}
		})
	}
}

func TestThePluginAnswersAnErrorWhenNothingWasSeen(t *testing.T) {
	absent := check{"present": false}
	plugin := plugintest.Start(t, "./cmd/serve", plugintest.NewVenue(""))
	closed := plugintest.Start(t, "./cmd/serve", plugintest.NewVenue("venue shell does not serve exec"))
	if said, _, failed := ask(t, closed, "bash", absent, nil); !strings.HasPrefix(failed, "invalid: ") {
		t.Errorf("without exec: %q, error %q", said, failed)
	}
	if seen, failed := plugintest.Check(t.Context(), t, closed, "port", check{"name": "bash"}, nil); !strings.HasPrefix(failed, "invalid: ") {
		t.Errorf("a call for another verb was served: %+v, error %q", seen, failed)
	}
	for _, c := range []struct {
		name  string
		input check
		want  string
	}{
		{"bash", check{"present": false, "version": check{"equals": "1"}}, "invalid: "},
		{"bash", check{"revision": check{"equals": "1"}}, "invalid: bash: "},
		{"bash", check{"hash": check{"equals": "1"}}, "invalid: bash: "},
		{"npm:typescript", absent, "unavailable: npm:typescript: nothing answers what the manager npm installed"},
		{"tsc", check{"package_map": check{"arch": "npm:typescript"}}, "unavailable: npm:typescript: "},
	} {
		if said, _, failed := ask(t, plugin, c.name, c.input, check{"os": []string{"arch"}}); !strings.HasPrefix(failed, c.want) {
			t.Errorf("%s %v: %q, error %q; want %q", c.name, c.input, said, failed, c.want)
		}
	}
	for why, scripts := range map[string]map[string]string{
		"no tool":     {},
		"no database": {"rpm": systems["arch"]["rpm"]},
		"no package":  {"dpkg-query": "echo 'config-files redis 5:8.0.2-3'"},
	} {
		tools(t, scripts)
		if said, _, failed := ask(t, plugin, "bash", absent, nil); !strings.HasPrefix(failed, "unavailable: bash: neither rpm nor dpkg nor pacman") {
			t.Errorf("%s: %q, error %q", why, said, failed)
		}
	}
}

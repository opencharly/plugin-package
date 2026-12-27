// Package pkg is the `package` check verb: it observes whether a package is installed where the check runs, and in
// which version (D-VERB-6).
//
// One server serves it in both places a plugin runs: core calls NewServer in its own process for
// the copy its binary carries, and cmd/serve starts the same server as a process of its own
// (D-CORE-4, D-PROTO-3).
package pkg

import (
	"context"
	"embed"
	"fmt"
	"strings"

	"github.com/opencharly/plugin-package/params"
	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/kit"
	"github.com/opencharly/spec/callerror"
	"github.com/opencharly/spec/matchers"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

//go:embed cue.mod schema
var module embed.FS

// NewServer is the plugin's method-table server.
func NewServer() pb.CharlyServer {
	return sdk.NewVerbServer("github.com/opencharly/plugin-package", module, "schema", "package", observe)
}

// probe prints `<name> <version>` for each installed package of every package tool that is there. A machine can
// have the tool of another system, with a database it cannot open, so the lists and not the exit status tell what
// was read. The whole list is read, because pacman answers for a name that another package only provides.
//
// dpkg also lists packages that are removed and left their configuration behind.
const probe = `if command -v rpm >/dev/null; then rpm -qa --qf '%{NAME} %{EVR}\n'; fi
if command -v dpkg-query >/dev/null; then dpkg-query -W -f '${db:Status-Status} ${Package} ${Version}\n' | sed -n 's/^installed //p'; fi
if command -v pacman >/dev/null; then pacman -Q; fi`

func observe(ctx context.Context, check *sdk.VerbCheck, in params.PackageCheck) (spec.CheckOutput, error) {
	if !in.Present && in.Version.Op != "" {
		return spec.CheckOutput{}, callerror.Errorf("invalid", "a package that must not be installed has no version to compare: write present: false alone")
	}
	name := nameOn(check.OS(), in)
	if manager, _, found := strings.Cut(name, ":"); found {
		return spec.CheckOutput{}, callerror.Errorf("unavailable", "%s: nothing answers what the manager %s installed", name, manager)
	}
	if in.Revision.Op != "" || in.Hash.Op != "" {
		return spec.CheckOutput{}, callerror.Errorf("invalid", "%s: a package of the operating system has a version, and no revision or hash", name)
	}
	stdout, stderr, _, err := check.Run(ctx, probe)
	if err != nil {
		return spec.CheckOutput{}, err
	}
	installed := versions(stdout)
	if len(installed) == 0 {
		return spec.CheckOutput{}, callerror.Errorf("unavailable", "%s: neither rpm nor dpkg nor pacman lists a package: %s", name, strings.TrimSpace(stderr))
	}
	of := installed[name] // several, when the system keeps them side by side as rpm does with kernels
	seen := fmt.Sprintf("the package %s is not installed", name)
	if len(of) > 0 {
		seen = fmt.Sprintf("the package %s is installed: %s", name, strings.Join(of, ", "))
	}
	if (len(of) > 0) != in.Present {
		return kit.Failf("%s", seen), nil
	}
	if in.Version.Op != "" {
		if err := matchers.MatchEach(of, []spec.Matcher{in.Version}); err != nil {
			return kit.Failf("%s: version: %s", seen, err), nil
		}
	}
	return kit.Observe(seen), nil
}

// nameOn is the package's name on an operating system, whose words are ordered from its own to its family's.
func nameOn(os []spec.Name, in params.PackageCheck) string {
	for _, word := range os {
		if name, ok := in.Package_map[string(word)]; ok {
			return string(name)
		}
	}
	return string(in.Name)
}

// versions reads the list probe prints.
func versions(list string) map[string][]string {
	of := map[string][]string{}
	for line := range strings.Lines(list) {
		if name, version, ok := strings.Cut(strings.TrimSpace(line), " "); ok {
			of[name] = append(of[name], version)
		}
	}
	return of
}

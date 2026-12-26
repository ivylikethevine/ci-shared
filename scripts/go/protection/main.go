// Protection fails unless each repos/<name>.toml repository has a `main` and
// a `dev` that its sync token cannot change except through a pull request,
// as internal/protect checks; rulesets/ holds the shared rulesets that pass,
// and this repository's `main` (rulesets/self.toml) is held to the same.
//
//	SYNC_TOKEN_<NAME>=<token>... scripts/go.sh protection [NAME...]
//	GH_TOKEN=<token> scripts/go.sh protection [NAME...]
//
// Each target is read with its own SYNC_TOKEN_<NAME>, else with GH_TOKEN;
// NAME limits the check to those targets. Fails closed: a missing token or an
// invalid repos/ config fails too. Prints one line per branch and exits 1 if
// any fails. Each token needs Metadata read on its target, and must be the
// one the sync writes with: the bypass is read for its actor. $CI_SHARED_DIR
// is the tree holding repos/ and rulesets/.
package main

import (
	"os"

	"ci-shared/scripts/go/internal/cli"
	"ci-shared/scripts/go/internal/protect"
	"ci-shared/scripts/go/internal/repos"
)

const (
	// afterName is where a program's own arguments start, and none an empty
	// count.
	afterName = 1
	none      = 0
)

func main() {
	os.Exit(run(os.Args[afterName:], os.Getenv("CI_SHARED_DIR"), os.Getenv("GH_TOKEN"),
		cli.NewWriter(os.Stdout), cli.NewWriter(os.Stderr)))
}

// run checks the repositories the names give, or all of them, and is the
// program's status.
func run(names []string, root, fallback string, stdout, stderr *cli.Writer) int {
	targets, self, problems := repos.Read(root)
	for _, problem := range problems {
		stderr.Print(problem)
	}

	if len(problems) > none {
		return cli.Finish(stdout, stderr, cli.StatusFailed)
	}

	chosen, err := repos.Choose(repos.CoveredOf(targets, self), names)
	if err != nil {
		stderr.Print(err.Error())

		return cli.Finish(stdout, stderr, cli.StatusFailed)
	}

	status := cli.StatusOK

	for i := range chosen {
		if !checkRepository(&chosen[i], fallback, stdout) {
			status = cli.StatusFailed
		}
	}

	return cli.Finish(stdout, stderr, status)
}

// checkRepository checks the repository with its own token, and is whether
// every branch is protected.
func checkRepository(target *repos.Covered, fallback string, stdout *cli.Writer) bool {
	token, err := target.Token(fallback)
	if err != nil {
		stdout.Print(protect.Annotation + target.Repository + "::" + err.Error())

		return false
	}

	return protect.Check(target, token, stdout)
}

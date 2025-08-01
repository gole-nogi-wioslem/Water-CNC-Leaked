package cmds

import (
	"arismcnc/database"
	"fmt"
	"io"

	"github.com/gliderlabs/ssh"
)

type CreditsCommand struct{}

func (c *CreditsCommand) Name() string {
	return "credits"
}

func (c *CreditsCommand) Execute(session ssh.Session, db *database.Database, args []string, output io.Writer) {
	fmt.Fprintln(output, "\033[38;5;33mNiggerCNC\033[0m - \033[38;5;33mVer. 1.1.5\033[0m")
	fmt.Fprintln(output, "Developed with simplicity, \033[38;5;33mCNC\033[0m is implemented in just \033[38;5;33m2500\033[0m lines of code!")
	fmt.Fprintln(output, "Authors: \033[38;5;33m@WankStains\033[0m & \033[38;5;33m@Wankstains\033[0m")
	fmt.Fprintln(output, "Main channel: \033[38;5;33mt.me/fatwankers\033[0m")
}

func (c *CreditsCommand) AdminOnly() bool {
	return false
}

func (c *CreditsCommand) Aliases() []string {
	return []string{"creds", "credits"}
}

func init() {
	CommandMap["credits"] = &CreditsCommand{}
}

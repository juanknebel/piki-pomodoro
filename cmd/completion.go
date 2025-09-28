package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

// completionCmd represents the completion command
var completionCmd = &cobra.Command{
	Use:   "completion [bash|zsh|fish|powershell]",
	Short: "Generate completion script",
	Long: `Generate the autocompletion script for piki-pomodoro for the specified shell.
See each sub-command's help for details on how to use the generated script.

Usage:
  piki-pomodoro completion [bash|zsh|fish|powershell]

Examples:
  # Bash
  source <(piki-pomodoro completion bash)

  # Zsh
  piki-pomodoro completion zsh > "${fpath[1]}/_piki-pomodoro"

  # Fish
  piki-pomodoro completion fish | source

  # PowerShell
  piki-pomodoro completion powershell | Out-String | Invoke-Expression`,
	DisableFlagsInUseLine: true,
	ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
	Args:                  cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	Run: func(cmd *cobra.Command, args []string) {
		switch args[0] {
		case "bash":
			cmd.Root().GenBashCompletion(os.Stdout)
		case "zsh":
			cmd.Root().GenZshCompletion(os.Stdout)
		case "fish":
			cmd.Root().GenFishCompletion(os.Stdout, true)
		case "powershell":
			cmd.Root().GenPowerShellCompletionWithDesc(os.Stdout)
		}
	},
}

func init() {
	rootCmd.AddCommand(completionCmd)
}
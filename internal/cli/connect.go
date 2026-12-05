package cli

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
	"metastackr/internal/gitutils"
)

const (
	defaultGitHubAppSlug  = "metastackr"
	defaultGitLabClientID = "81a2a92df4cbfc8d514aa59e1a3a8b33dcbd235a9431508f33bcbb5120ceaa58"
	defaultGitLabURL      = "https://gitlab.com"
	defaultServerURL      = "https://api.metastac.kr"
	githubAppInstallURL   = "https://github.com/apps/metastackr"
	gitlabOAuthConnectURL = "https://gitlab.com/oauth/authorize?client_id=81a2a92df4cbfc8d514aa59e1a3a8b33dcbd235a9431508f33bcbb5120ceaa58&redirect_uri=https://api.metastac.kr/oauth/gitlab/callback&response_type=code&scope=api+read_repository+write_repository"
)

var openBrowserFn = openBrowserURL

func envOrDefault(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func buildGitHubAppURL(app string) string {
	app = strings.TrimSpace(app)
	if app == "" {
		app = defaultGitHubAppSlug
	}
	if strings.HasPrefix(app, "http://") || strings.HasPrefix(app, "https://") {
		return app
	}
	return fmt.Sprintf("https://github.com/apps/%s", strings.TrimPrefix(app, "/"))
}

func buildGitLabOAuthURL(gitlabURL, clientID, serverURL string) string {
	gl := strings.TrimSuffix(strings.TrimSpace(gitlabURL), "/")
	if gl == "" {
		gl = defaultGitLabURL
	}
	cid := strings.TrimSpace(clientID)
	if cid == "" {
		cid = defaultGitLabClientID
	}
	srv := strings.TrimSuffix(strings.TrimSpace(serverURL), "/")
	if srv == "" {
		srv = defaultServerURL
	}
	return fmt.Sprintf("%s/oauth/authorize?client_id=%s&redirect_uri=%s/oauth/gitlab/callback&response_type=code&scope=api+read_repository+write_repository", gl, cid, srv)
}

func openBrowserURL(target string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", target)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	default:
		cmd = exec.Command("xdg-open", target)
	}
	return cmd.Start()
}

func newConnectCmd() *cobra.Command {
	var noOpen bool
	var appSlug string
	var clientID string
	var serverURL string
	var gitlabURL string

	cmd := &cobra.Command{
		Use:     "connect [github|gitlab]",
		Aliases: []string{"auth"},
		Short:   "Open the GitHub App install or GitLab OAuth authorization page",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			provider := ""
			if len(args) == 1 {
				provider = strings.ToLower(strings.TrimSpace(args[0]))
				if provider != "github" && provider != "gitlab" {
					errMsg := fmt.Sprintf("unsupported platform %q: expected 'github' or 'gitlab'", args[0])
					if jsonOutput {
						printJSON(false, errMsg, nil)
					}
					return fmt.Errorf("%s", errMsg)
				}
			} else if cwd, err := os.Getwd(); err == nil {
				remoteURL, _ := gitutils.ExecGit(cwd, "config", "--get", "remote.origin.url")
				detected := gitutils.DetectVCSProvider(cwd, remoteURL)
				if detected == "github" || detected == "gitlab" {
					provider = detected
				}
			}

			resolvedGH := buildGitHubAppURL(appSlug)
			resolvedGL := buildGitLabOAuthURL(gitlabURL, clientID, serverURL)

			if provider == "" {
				if jsonOutput {
					printJSON(true, "Specify 'github' or 'gitlab' to open a platform connection URL", map[string]interface{}{
						"github_url": resolvedGH,
						"gitlab_url": resolvedGL,
					})
					return nil
				}
				fmt.Println("Connect MetaStackr to your Git platform (choose one):")
				fmt.Printf("  GitHub App:   %s\n", resolvedGH)
				fmt.Printf("  GitLab OAuth: %s\n\n", resolvedGL)
				fmt.Println("Tip: Run 'git meta connect github' or 'git meta connect gitlab' to open directly in your browser.")
				return nil
			}

			targetURL := resolvedGH
			label := "MetaStackr GitHub App"
			if provider == "gitlab" {
				targetURL = resolvedGL
				label = "GitLab OAuth"
			}

			opened := false
			var openErr error
			if !noOpen && !jsonOutput {
				openErr = openBrowserFn(targetURL)
				opened = openErr == nil
			}

			if jsonOutput {
				printJSON(true, fmt.Sprintf("Platform connect URL for %s", provider), map[string]interface{}{
					"provider": provider,
					"url":      targetURL,
					"opened":   false,
				})
				return nil
			}

			fmt.Printf("Connecting %s (%s):\n  %s\n", label, provider, targetURL)
			if noOpen {
				fmt.Println("Open the URL above in your browser to complete setup.")
			} else if opened {
				fmt.Println("Opened in your default browser.")
			} else if openErr != nil {
				fmt.Printf("Could not open browser automatically (%v). Open the URL above manually.\n", openErr)
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&noOpen, "no-open", false, "Print the connection URL without opening a browser")
	cmd.Flags().StringVar(&appSlug, "app", envOrDefault("METASTACKR_GITHUB_APP", defaultGitHubAppSlug), "GitHub App slug or full installation URL (env: METASTACKR_GITHUB_APP)")
	cmd.Flags().StringVar(&clientID, "client-id", envOrDefault("GITLAB_CLIENT_ID", defaultGitLabClientID), "GitLab OAuth client ID (env: GITLAB_CLIENT_ID)")
	cmd.Flags().StringVar(&serverURL, "server", envOrDefault("METASTACKR_SERVER_URL", defaultServerURL), "MetaStackr backend server URL for GitLab OAuth callback (env: METASTACKR_SERVER_URL)")
	cmd.Flags().StringVar(&gitlabURL, "gitlab-url", envOrDefault("GITLAB_URL", defaultGitLabURL), "GitLab instance base URL (env: GITLAB_URL)")

	return cmd
}

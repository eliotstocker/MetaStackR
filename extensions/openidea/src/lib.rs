use openidea_plugin::commit::{CommitChecks, CommitProblem};
use openidea_plugin::host;
use openidea_plugin::views::{Body, Button, TreeItem, View, ViewEvent, Viewport, Views};
use openidea_plugin::{
    register_plugin, CommitDraft, Error, Event, Invocation, McpProvider, NotificationLevel, Plugin, Project,
    StatusItem,
};
use serde_json::Value;

const STATUS_ITEM_ID: &str = "metastackr.status";
const STATUS_VIEW_ID: &str = "status";

#[derive(Default)]
pub struct MetaStackrPlugin;

pub fn is_metastackr_project(project: &Project) -> bool {
    if let Ok(agents) = project.read_file("AGENTS.md") {
        if agents.contains("MetaStackr") || agents.contains("git-meta") || agents.contains("git meta") {
            return true;
        }
    }
    if let Ok(hook) = project.read_file(".git/hooks/post-checkout") {
        if hook.contains("git-meta") || hook.contains("git meta") {
            return true;
        }
    }
    false
}

pub fn parse_submodule_paths(gitmodules: &str) -> Vec<String> {
    let mut paths = Vec::new();
    for line in gitmodules.lines() {
        let trimmed = line.trim();
        if let Some(rest) = trimmed.strip_prefix("path") {
            let after_eq = rest.trim_start();
            if let Some(val) = after_eq.strip_prefix('=') {
                let p = val.trim().trim_end_matches('/').to_owned();
                if !p.is_empty() {
                    paths.push(p);
                }
            }
        }
    }
    paths
}

fn run_git_meta(project: &Project, args: &[String]) -> Result<String, Error> {
    let mut full_args = args.to_vec();
    full_args.push("--json".into());

    let out = project.run_process("git-meta", &full_args, None)?;
    let stdout = out.stdout.trim();
    if out.status.unwrap_or(1) != 0 && stdout.is_empty() {
        let msg = if out.stderr.trim().is_empty() {
            "git-meta failed".into()
        } else {
            out.stderr.trim().to_owned()
        };
        return Err(Error::Failed(msg));
    }

    if let Ok(parsed) = serde_json::from_str::<Value>(stdout) {
        if parsed.get("success").and_then(Value::as_bool) == Some(false) {
            let err_msg = parsed
                .get("message")
                .and_then(Value::as_str)
                .unwrap_or("git-meta returned an error");
            return Err(Error::Failed(err_msg.to_owned()));
        }
    }

    Ok(stdout.to_owned())
}

fn format_drift(uncommitted: bool, unpushed: u64) -> String {
    let mut parts = Vec::new();
    if uncommitted {
        parts.push("dirty".to_owned());
    }
    if unpushed > 0 {
        parts.push(format!("{unpushed} unpushed"));
    }
    if parts.is_empty() {
        "clean".to_owned()
    } else {
        parts.join(", ")
    }
}

pub fn parse_status_view(raw_json: &str) -> (Vec<TreeItem>, String, Option<String>) {
    let Ok(root) = serde_json::from_str::<Value>(raw_json) else {
        return (
            vec![TreeItem::new("err", "Unable to parse git-meta status output")],
            "Status error".into(),
            None,
        );
    };

    let data = root.get("data").unwrap_or(&root);
    let Some(local) = data.get("local_status") else {
        let msg = root
            .get("message")
            .and_then(Value::as_str)
            .unwrap_or("No MetaStackr status available");
        return (vec![TreeItem::new("empty", msg)], msg.into(), None);
    };

    let branch = local.get("meta_branch").and_then(Value::as_str).unwrap_or("detached");
    let root_dirty = local.get("has_uncommitted").and_then(Value::as_bool).unwrap_or(false);
    let root_unpushed = local.get("unpushed_commits").and_then(Value::as_u64).unwrap_or(0);
    let root_drift = format_drift(root_dirty, root_unpushed);

    let mut items = vec![TreeItem::new("branch", &format!("Branch: {branch}")).detail(&root_drift)];

    let remote = data.get("remote_pr");
    let meta_pr = remote.and_then(|r| r.get("MetaPR")).filter(|v| !v.is_null());
    let reachable = remote
        .and_then(|r| r.get("Reachable"))
        .and_then(Value::as_bool)
        .unwrap_or(false);

    let footer = if let Some(pr) = meta_pr {
        let num = pr.get("pr_number").and_then(Value::as_u64).unwrap_or(0);
        let st = pr.get("status").and_then(Value::as_str).unwrap_or("OPEN");
        items.push(TreeItem::new("meta-pr", &format!("Meta PR #{num}")).detail(st));
        format!("Meta PR #{num} ({st})")
    } else if !reachable {
        items.push(TreeItem::new("meta-pr", "Meta PR: Backend offline").detail("local drift only"));
        "Backend offline (local drift only)".into()
    } else {
        items.push(TreeItem::new("meta-pr", "Meta PR: None").detail("no open PR for branch"));
        "No open Meta PR".into()
    };

    let child_prs = meta_pr
        .and_then(|pr| pr.get("child_prs"))
        .and_then(Value::as_array)
        .cloned()
        .unwrap_or_default();

    if let Some(subs) = local.get("submodules").and_then(Value::as_array) {
        for (idx, sub) in subs.iter().enumerate() {
            let Some(path) = sub.get("path").and_then(Value::as_str) else {
                continue;
            };
            let sub_branch = sub.get("branch").and_then(Value::as_str).unwrap_or("detached");
            let sub_dirty = sub.get("has_uncommitted").and_then(Value::as_bool).unwrap_or(false);
            let sub_unpushed = sub.get("unpushed_commits").and_then(Value::as_u64).unwrap_or(0);
            let drift = format_drift(sub_dirty, sub_unpushed);

            let child_pr = child_prs.iter().find(|c| c.get("submodule_path").and_then(Value::as_str) == Some(path));
            let pr_text = match child_pr {
                Some(cp) => {
                    let cnum = cp.get("pr_number").and_then(Value::as_u64).unwrap_or(0);
                    let cst = cp.get("status").and_then(Value::as_str).unwrap_or("OPEN");
                    format!("PR #{cnum} ({cst})")
                }
                None => "no PR".into(),
            };

            items.push(
                TreeItem::new(&format!("sub:{idx}:{path}"), path)
                    .detail(&format!("{sub_branch} | {drift} | {pr_text}")),
            );
        }
    }

    let badge_text = Some(format!("Meta: {branch}"));
    (items, footer, badge_text)
}

fn update_status_bar_for_projects() {
    let Ok(projects) = host::projects() else {
        host::remove_status_item(STATUS_ITEM_ID);
        return;
    };
    for project in projects {
        if is_metastackr_project(&project) {
            let label = match project.vcs_status() {
                Ok(Some(vcs)) => format!("Meta: {}", vcs.branch.unwrap_or_else(|| "detached".into())),
                _ => "MetaStackr: Active".into(),
            };
            host::set_status_item(
                STATUS_ITEM_ID,
                &StatusItem {
                    text: label,
                    tooltip: Some("MetaStackr active repository (click to refresh status)".into()),
                    command: Some("status".into()),
                },
            );
            return;
        }
    }
    host::remove_status_item(STATUS_ITEM_ID);
}

fn resolve_project(ctx: &Invocation) -> Result<Project, Error> {
    if let Some(p) = ctx.project() {
        return Ok(p);
    }
    let projects = host::projects()?;
    projects
        .into_iter()
        .next()
        .ok_or_else(|| Error::Failed("no project is open".into()))
}

fn execute_commit_command(project: &Project, arg: Option<&str>) -> Result<String, Error> {
    let msg = match arg.map(str::trim).filter(|s| !s.is_empty()) {
        Some(m) => m.to_owned(),
        None => match host::pending_commit().ok().flatten() {
            Some(draft) if !draft.message.trim().is_empty() => draft.message,
            _ => {
                return Err(Error::Invalid(
                    "enter a commit message in the Commit box or pass one as an argument".into(),
                ))
            }
        },
    };
    run_git_meta(project, &["commit".into(), "-m".into(), msg])
}

impl Plugin for MetaStackrPlugin {
    fn run_command(&mut self, id: &str, ctx: &Invocation, arg: Option<&str>) -> Result<Option<String>, Error> {
        let project = resolve_project(ctx)?;
        if !is_metastackr_project(&project) {
            return Err(Error::Failed("MetaStackr is not initialized in this repository".into()));
        }

        match id {
            "status" => {
                host::refresh_view(STATUS_VIEW_ID);
                update_status_bar_for_projects();
                Ok(None)
            }
            "commit" => {
                execute_commit_command(&project, arg)?;
                host::notify(NotificationLevel::Info, "MetaStackr", "Coordinated commit completed.");
                host::refresh_view(STATUS_VIEW_ID);
                Ok(None)
            }
            "push" => {
                run_git_meta(&project, &["push".into()])?;
                host::notify(NotificationLevel::Info, "MetaStackr", "Bottom-up push succeeded.");
                host::refresh_view(STATUS_VIEW_ID);
                Ok(None)
            }
            "sync" => {
                run_git_meta(&project, &["sync".into()])?;
                host::notify(NotificationLevel::Info, "MetaStackr", "Submodules synced with upstream.");
                host::refresh_view(STATUS_VIEW_ID);
                Ok(None)
            }
            _ => Err(Error::NotFound(format!("unknown command {id}"))),
        }
    }

    fn handle_events(&mut self, events: &[Event], _ctx: &Invocation) {
        if events
            .iter()
            .any(|e| matches!(e, Event::EditorFocused(_) | Event::ProjectClosed(_) | Event::VcsChanged(_)))
        {
            update_status_bar_for_projects();
            host::refresh_view(STATUS_VIEW_ID);
        }
    }
}

impl Views for MetaStackrPlugin {
    fn render(&mut self, view: &str, _viewport: Option<Viewport>, ctx: &Invocation) -> Result<View, Error> {
        if view != STATUS_VIEW_ID {
            return Err(Error::NotFound(format!("unknown view {view}")));
        }

        let Some(project) = ctx.project() else {
            return Ok(View::message("Open a MetaStackr workspace to inspect branch and PR status."));
        };

        if !is_metastackr_project(&project) {
            return Ok(View::message(
                "MetaStackr is not initialized in this repository. Run 'git meta init' in a terminal to enable it.",
            ));
        }

        let raw = match run_git_meta(&project, &["status".into()]) {
            Ok(out) => out,
            Err(err) => {
                return Ok(
                    View::message(&format!("Unable to run git-meta status: {err}"))
                        .button(Button::new("refresh", "Refresh").icon("refresh")),
                );
            }
        };

        let (items, footer, _) = parse_status_view(&raw);
        Ok(View::new(Body::Tree(items))
            .button(Button::new("refresh", "Refresh").icon("refresh"))
            .button(Button::new("push", "Push").icon("upload"))
            .button(Button::new("sync", "Sync").icon("sync"))
            .status(&footer))
    }

    fn handle(&mut self, view: &str, event: ViewEvent, ctx: &Invocation) -> Result<(), Error> {
        if view != STATUS_VIEW_ID {
            return Err(Error::NotFound(format!("unknown view {view}")));
        }

        if let ViewEvent::Button(btn) = event {
            match btn.as_str() {
                "refresh" => {
                    host::refresh_view(STATUS_VIEW_ID);
                }
                "push" | "sync" => {
                    self.run_command(&btn, ctx, None)?;
                }
                _ => {}
            }
        }
        Ok(())
    }
}

impl CommitChecks for MetaStackrPlugin {
    fn check(&mut self, check: &str, draft: &CommitDraft, ctx: &Invocation) -> Result<Vec<CommitProblem>, Error> {
        if check != "submodule-guard" {
            return Ok(Vec::new());
        }

        let Some(project) = ctx.project() else {
            return Ok(Vec::new());
        };
        if !is_metastackr_project(&project) {
            return Ok(Vec::new());
        }

        let root = project.root()?.trim_end_matches('/').to_owned();
        let sub_paths = project
            .read_file(".gitmodules")
            .map(|gm| parse_submodule_paths(&gm))
            .unwrap_or_default();

        let touches_submodule = draft.changes.iter().any(|change| {
            let repo = change.repository.trim_end_matches('/');
            if repo != root {
                return true;
            }
            let rel = change
                .path
                .strip_prefix(&root)
                .map(|p| p.trim_start_matches('/').trim_end_matches('/'))
                .unwrap_or("");
            sub_paths.iter().any(|sub| rel == sub)
        });

        if touches_submodule {
            return Ok(vec![CommitProblem::new(
                "Submodule changes belong in a coordinated MetaStackr commit. Use 'MetaStackr: Commit' (git meta commit).",
            )]);
        }

        Ok(Vec::new())
    }
}

impl McpProvider for MetaStackrPlugin {
    fn call(&mut self, tool: &str, arguments: &str, ctx: &Invocation) -> Result<String, Error> {
        let project = resolve_project(ctx)?;
        if !is_metastackr_project(&project) {
            return Err(Error::Failed("MetaStackr is not initialized in this workspace.".into()));
        }

        let parsed: Value = if arguments.trim().is_empty() {
            Value::Object(Default::default())
        } else {
            serde_json::from_str(arguments).map_err(|e| Error::Invalid(format!("invalid JSON arguments: {e}")))?
        };

        let args: Vec<String> = match tool {
            "status" => vec!["status".into()],
            "push" => vec!["push".into()],
            "sync" => vec!["sync".into()],
            "commit" => {
                let message = parsed
                    .get("message")
                    .and_then(Value::as_str)
                    .map(str::trim)
                    .filter(|s| !s.is_empty())
                    .ok_or_else(|| Error::Invalid("missing commit message".into()))?;
                let mut cmd = vec!["commit".into(), "-m".into(), message.to_owned()];
                if parsed.get("staged").and_then(Value::as_bool) == Some(true) {
                    cmd.push("--staged".into());
                }
                cmd
            }
            "checkout" => {
                let branch = parsed
                    .get("branch")
                    .and_then(Value::as_str)
                    .map(str::trim)
                    .filter(|s| !s.is_empty())
                    .ok_or_else(|| Error::Invalid("missing branch name".into()))?;
                let mut cmd = vec!["checkout".into()];
                if parsed.get("create").and_then(Value::as_bool) == Some(true) {
                    cmd.push("-b".into());
                }
                cmd.push(branch.to_owned());
                cmd
            }
            _ => return Err(Error::NotFound(format!("unknown MCP tool {tool}"))),
        };

        run_git_meta(&project, &args)
    }
}

register_plugin!(MetaStackrPlugin, views, commit_checks, mcp);

#[cfg(test)]
mod tests {
    use super::*;
    use openidea_plugin::mock::MockHost;
    use openidea_plugin::{CommitChange, ProcessOutput};

    const SAMPLE_STATUS_JSON: &str = r#"{
        "success": true,
        "message": "",
        "data": {
            "local_status": {
                "meta_repo_path": "/project",
                "meta_branch": "feat/auth",
                "has_uncommitted": false,
                "unpushed_commits": 1,
                "submodules": [
                    {
                        "path": "sub/orders",
                        "branch": "feat/auth",
                        "has_uncommitted": true,
                        "unpushed_commits": 0
                    },
                    {
                        "path": "sub/payments",
                        "branch": "feat/auth",
                        "has_uncommitted": false,
                        "unpushed_commits": 2
                    }
                ]
            },
            "remote_pr": {
                "Reachable": true,
                "MetaPR": {
                    "pr_number": 12,
                    "status": "OPEN",
                    "child_prs": [
                        {
                            "submodule_path": "sub/orders",
                            "pr_number": 4,
                            "status": "MERGED"
                        }
                    ]
                }
            }
        }
    }"#;

    #[test]
    fn parses_gitmodules_paths_cleanly() {
        let gm = "[submodule \"orders\"]\n    path = sub/orders\n[submodule \"pay\"]\n\tpath = sub/payments/\n";
        assert_eq!(parse_submodule_paths(gm), vec!["sub/orders", "sub/payments"]);
    }

    #[test]
    fn parses_status_json_into_tree_items() {
        let (items, footer, badge) = parse_status_view(SAMPLE_STATUS_JSON);
        assert_eq!(footer, "Meta PR #12 (OPEN)");
        assert_eq!(badge.as_deref(), Some("Meta: feat/auth"));
        assert_eq!(items.len(), 4);
        assert_eq!(items[0].label, "Branch: feat/auth");
        assert_eq!(items[0].detail.as_deref(), Some("1 unpushed"));
        assert_eq!(items[2].label, "sub/orders");
        assert_eq!(items[2].detail.as_deref(), Some("feat/auth | dirty | PR #4 (MERGED)"));
        assert_eq!(items[3].detail.as_deref(), Some("feat/auth | 2 unpushed | no PR"));
    }

    #[test]
    fn stays_silent_and_allows_commits_outside_metastackr_repos() {
        let host = MockHost::install().with_capabilities(&[
            "project.read",
            "vcs.read",
            "events",
            "process:git-meta",
        ]);
        let mut plugin = MetaStackrPlugin;
        let draft = CommitDraft {
            revision: 1,
            message: "normal commit".into(),
            amend: false,
            changes: vec![CommitChange {
                repository: "/project".into(),
                path: "/project/src/main.rs".into(),
                old_path: None,
                status: "modified".into(),
                diff: None,
                truncated: false,
            }],
        };

        let problems = plugin.check("submodule-guard", &draft, &host.invocation()).unwrap();
        assert!(problems.is_empty());

        let err = plugin.call("status", "{}", &host.invocation()).unwrap_err();
        assert!(err.to_string().contains("not initialized"));
    }

    #[test]
    fn commit_check_blocks_uncoordinated_submodule_commits() {
        let host = MockHost::install().with_capabilities(&[
            "project.read",
            "vcs.read",
            "events",
            "process:git-meta",
        ]);
        host.add_file("AGENTS.md", "# MetaStackr\nUse git-meta commit.");
        let mut plugin = MetaStackrPlugin;
        let draft = CommitDraft {
            revision: 1,
            message: "wip".into(),
            amend: false,
            changes: vec![CommitChange {
                repository: "/project/sub/orders".into(),
                path: "/project/sub/orders/lib.rs".into(),
                old_path: None,
                status: "modified".into(),
                diff: None,
                truncated: false,
            }],
        };

        let problems = plugin.check("submodule-guard", &draft, &host.invocation()).unwrap();
        assert_eq!(problems.len(), 1);
        assert!(problems[0].message.contains("git meta commit"));
    }

    #[test]
    fn views_and_mcp_tools_invoke_git_meta_json() {
        let host = MockHost::install().with_capabilities(&[
            "project.read",
            "vcs.read",
            "events",
            "process:git-meta",
        ]);
        host.add_file("AGENTS.md", "MetaStackr workspace");
        host.on_process("git-meta", |args, _| {
            let stdout = if args.first().map(String::as_str) == Some("status") {
                SAMPLE_STATUS_JSON.to_owned()
            } else {
                r#"{"success":true,"message":"ok"}"#.to_owned()
            };
            Ok(ProcessOutput {
                status: Some(0),
                stdout,
                stderr: String::new(),
            })
        });

        let mut plugin = MetaStackrPlugin;
        let view = plugin.render(STATUS_VIEW_ID, None, &host.invocation()).unwrap();
        assert_eq!(view.status.as_deref(), Some("Meta PR #12 (OPEN)"));
        assert_eq!(view.toolbar.len(), 3);

        let res = plugin
            .call("commit", r#"{"message":"feat: sync","staged":true}"#, &host.invocation())
            .unwrap();
        assert!(res.contains("true"));
        assert_eq!(
            host.process_runs().last().unwrap().args,
            vec!["commit", "-m", "feat: sync", "--staged", "--json"]
        );
    }
}

'use strict';

const fs = require('fs');
const path = require('path');

function escapeHtml(val) {
    return String(val === undefined || val === null ? '' : val)
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;')
        .replace(/'/g, '&#39;');
}

function formatDurationMs(ms) {
    if(!ms || ms < 1) {
        return '0ms';
    }
    if(ms < 1000) {
        return `${ms}ms`;
    }
    return `${(ms / 1000).toFixed(2)}s`;
}

function formatCliOutput(raw, maxLen = 6000) {
    const text = String(raw || '').trim();
    if(text.length < 1) {
        return '';
    }
    let formatted = text;
    if(text.startsWith('{') || text.startsWith('[')) {
        try {
            formatted = JSON.stringify(JSON.parse(text), null, 2);
        } catch {
            //keep raw text when stdout is not strict JSON
        }
    }
    if(formatted.length > maxLen) {
        return `${formatted.slice(0, maxLen)}\n... [truncated ${formatted.length - maxLen} chars]`;
    }
    return formatted;
}

function summarizeCommandBurst(commands) {
    if(!commands || commands.length < 1) {
        return 'CLI execution';
    }
    const metaSubs = [];
    const otherBins = [];
    commands.forEach(c => {
        const parts = String(c.cmd || '').trim().split(/\s+/);
        if(parts[0] === 'git-meta' && parts[1]) {
            if(metaSubs.indexOf(parts[1]) < 0) {
                metaSubs.push(`git-meta ${parts[1]}`);
            }
        } else if(parts[0] === 'git' && parts[1]) {
            const label = `git ${parts[1]}`;
            if(otherBins.indexOf(label) < 0) {
                otherBins.push(label);
            }
        } else if(parts[0] && otherBins.indexOf(parts[0]) < 0) {
            otherBins.push(parts[0]);
        }
    });
    if(metaSubs.length > 0) {
        const suffix = commands.length > metaSubs.length ? ` (+${commands.length - metaSubs.length} ops)` : '';
        return `${metaSubs.join(' / ')}${suffix}`;
    }
    const preview = otherBins.slice(0, 3).join(', ');
    const extra = otherBins.length > 3 ? ` +${otherBins.length - 3} more` : '';
    return `${preview}${extra} (${commands.length} ${commands.length === 1 ? 'cmd' : 'cmds'})`;
}

class Reporter {
    constructor(outputDir, meta = {}) {
        this.outputDir = path.resolve(outputDir);
        this.screenshotsDir = path.join(this.outputDir, 'screenshots');
        this.startEpoch = Date.now();
        this.startedAt = new Date(this.startEpoch).toISOString();
        this.finishedAt = null;
        this.status = 'running';
        this.failedStep = null;
        this.error = null;
        this.meta = meta;
        this.repos = {};
        this.cleanup = null;
        this.timeline = [];
        this.screenshotCount = 0;

        fs.mkdirSync(this.screenshotsDir, {recursive: true});
    }

    elapsedMs() {
        return Date.now() - this.startEpoch;
    }

    formatDuration(ms) {
        return formatDurationMs(ms);
    }

    log(type, message, details = {}) {
        const entry = {
            t: this.elapsedMs(),
            timestamp: new Date().toISOString(),
            type,
            message,
            ...details
        };
        this.timeline.push(entry);
        const prefix = `[+${this.formatDuration(entry.t)}] [${type.toUpperCase()}]`;
        console.log(`${prefix} ${message}`);
        return entry;
    }

    async step(id, title, fn, onErrorContext) {
        const start = Date.now();
        this.log('step_start', `${id}: ${title}`, {stepId: id, title});
        try {
            const result = await fn();
            const durationMs = Date.now() - start;
            this.log('step_pass', `${id}: ${title} (${this.formatDuration(durationMs)})`, {
                stepId: id,
                title,
                durationMs
            });
            return result;
        } catch(err) {
            const durationMs = Date.now() - start;
            let extra = {};
            if(typeof onErrorContext === 'function') {
                try {
                    extra = (await onErrorContext(err)) || {};
                } catch(ctxErr) {
                    extra = {contextCaptureError: ctxErr.message};
                }
            }
            this.status = 'failed';
            if(!this.failedStep) {
                this.failedStep = {
                    id,
                    title,
                    durationMs,
                    message: err.message,
                    stack: err.stack
                };
                this.error = {
                    message: err.message,
                    stack: err.stack
                };
            }
            this.log('step_fail', `${id}: ${title} FAILED (${this.formatDuration(durationMs)}): ${err.message}`, {
                stepId: id,
                title,
                durationMs,
                error: err.message,
                stack: err.stack,
                ...extra
            });
            throw err;
        }
    }

    recordCommand(cmd, cwd, result) {
        const {exitCode = 0, durationMs = 0, stdout = '', stderr = ''} = result || {};
        const ok = exitCode === 0;
        const msg = `cmd (${exitCode}, ${this.formatDuration(durationMs)}): ${cmd}`;
        return this.log(ok ? 'command' : 'command_error', msg, {
            cmd,
            cwd,
            exitCode,
            durationMs,
            stdout,
            stderr
        });
    }

    recordAssertion(label, passed, details = {}) {
        const type = passed ? 'assert_pass' : 'assert_fail';
        this.log(type, `${passed ? 'PASS' : 'FAIL'}: ${label}`, {label, passed, ...details});
        if(!passed) {
            const detailStr = Object.keys(details).length > 0 ? ` (${JSON.stringify(details)})` : '';
            throw new Error(`Assertion failed: ${label}${detailStr}`);
        }
    }

    async saveScreenshot(page, slug, caption) {
        if(!page || page.isClosed()) {
            this.log('warn', `Cannot capture screenshot '${slug}': browser page unavailable`);
            return null;
        }
        this.screenshotCount += 1;
        const num = String(this.screenshotCount).padStart(2, '0');
        const safeSlug = String(slug || 'capture').replace(/[^a-zA-Z0-9_-]/g, '-').slice(0, 64);
        const fileName = `${num}-${safeSlug}.png`;
        const absPath = path.join(this.screenshotsDir, fileName);
        const relPath = path.join('screenshots', fileName);

        await page.screenshot({path: absPath, fullPage: true});
        const pageUrl = page.url();
        this.log('screenshot', `${caption || safeSlug} -> ${relPath}`, {
            file: relPath,
            caption: caption || safeSlug,
            url: pageUrl
        });
        return relPath;
    }

    finish(statusOverride) {
        if(statusOverride) {
            this.status = statusOverride;
        } else if(this.status === 'running') {
            this.status = 'passed';
        }
        this.finishedAt = new Date().toISOString();
    }

    toJSON() {
        return {
            status: this.status,
            startedAt: this.startedAt,
            finishedAt: this.finishedAt,
            durationMs: this.elapsedMs(),
            meta: this.meta,
            repos: this.repos,
            failedStep: this.failedStep,
            error: this.error,
            cleanup: this.cleanup,
            timeline: this.timeline
        };
    }

    writeReports() {
        fs.mkdirSync(this.outputDir, {recursive: true});
        const jsonPath = path.join(this.outputDir, 'report.json');
        const htmlPath = path.join(this.outputDir, 'report.html');
        const data = this.toJSON();
        fs.writeFileSync(jsonPath, JSON.stringify(data, null, 2));
        fs.writeFileSync(htmlPath, Reporter.renderHtmlFromData(data));
        return {jsonPath, htmlPath};
    }

    static buildWalkthroughSlides(data) {
        const slides = [];
        const timeline = (data && data.timeline) || [];
        let currentStepId = 'init';
        let currentStepTitle = 'Run Initialization';
        let pendingCmds = [];
        let cmdAssertions = [];
        let browserAssertions = [];
        let browserNotes = [];

        const flushCommands = () => {
            if(pendingCmds.length < 1) {
                return;
            }
            const firstT = pendingCmds[0].t;
            const totalDuration = pendingCmds.reduce((sum, c) => sum + (c.durationMs || 0), 0);
            const hasError = pendingCmds.some(c => c.exitCode !== 0);
            const title = summarizeCommandBurst(pendingCmds);
            const isCleanup = currentStepId === 'cleanup';
            const descPrefix = isCleanup ? 'Cleanup' : `${currentStepId}: ${currentStepTitle}`;
            const statusText = hasError ? 'one or more commands exited non-zero' : 'all commands succeeded';
            slides.push({
                kind: 'terminal',
                stepId: currentStepId,
                stepTitle: currentStepTitle,
                t: firstT,
                durationMs: totalDuration,
                title,
                description: `${descPrefix}. Executed ${pendingCmds.length} CLI ${pendingCmds.length === 1 ? 'command' : 'commands'} (${statusText}).`,
                hasError,
                assertions: cmdAssertions.slice(),
                commands: pendingCmds.map(c => ({
                    cmd: c.cmd,
                    cwdShort: c.cwd ? path.basename(c.cwd) : 'workspace',
                    exitCode: c.exitCode,
                    durationMs: c.durationMs,
                    stdoutFormatted: formatCliOutput(c.stdout),
                    stderr: formatCliOutput(c.stderr, 2000)
                }))
            });
            pendingCmds = [];
            cmdAssertions = [];
        };

        timeline.forEach(ev => {
            if(ev.type === 'step_start') {
                flushCommands();
                browserAssertions = [];
                browserNotes = [];
                currentStepId = ev.stepId || 'step';
                currentStepTitle = ev.title || ev.message || currentStepId;
                return;
            }
            if(ev.type === 'command' || ev.type === 'command_error') {
                pendingCmds.push({
                    t: ev.t || 0,
                    cmd: ev.cmd || ev.message,
                    cwd: ev.cwd || '',
                    exitCode: ev.exitCode || 0,
                    durationMs: ev.durationMs || 0,
                    stdout: ev.stdout || '',
                    stderr: ev.stderr || ''
                });
                return;
            }
            if(ev.type === 'assert_pass' || ev.type === 'assert_fail') {
                const aItem = {label: ev.label || ev.message, passed: Boolean(ev.passed)};
                if(pendingCmds.length > 0) {
                    cmdAssertions.push(aItem);
                } else {
                    browserAssertions.push(aItem);
                }
                return;
            }
            if(ev.type === 'browser') {
                if(ev.message && ev.message.indexOf('Saved Playwright') < 0 && ev.message.indexOf('Playwright tracing active') < 0) {
                    browserNotes.push(ev.message);
                }
                return;
            }
            if(ev.type === 'screenshot' && ev.file) {
                flushCommands();
                const noteText = browserNotes.length > 0 ? ` ${browserNotes[browserNotes.length - 1]}.` : '';
                slides.push({
                    kind: 'browser',
                    stepId: currentStepId,
                    stepTitle: currentStepTitle,
                    t: ev.t || 0,
                    file: ev.file,
                    caption: ev.caption || ev.file,
                    url: ev.url || '',
                    description: `${currentStepId}: ${currentStepTitle}.${noteText}`,
                    assertions: browserAssertions.slice()
                });
                browserAssertions = [];
                browserNotes = [];
                return;
            }
            if(ev.type === 'step_pass' || ev.type === 'step_fail') {
                flushCommands();
                if(ev.type === 'step_fail' && data.cleanup) {
                    currentStepId = 'cleanup';
                    currentStepTitle = 'Teardown & Remote Repository Cleanup';
                }
                if(ev.stepId === 's4-02-verify-guard-and-manual-merge') {
                    currentStepId = 'cleanup';
                    currentStepTitle = 'Teardown & Remote Repository Cleanup';
                }
            }
        });

        flushCommands();

        //capture cleanup summary if no raw cleanup shell commands were recorded as command events
        const hasCleanupSlide = slides.some(s => s.stepId === 'cleanup');
        if(!hasCleanupSlide && data && data.cleanup) {
            const deleted = data.cleanup.deletedRepos || [];
            const failed = data.cleanup.failedRepos || [];
            const cleanupLines = deleted.map(r => `gh repo delete ${r} --yes`).concat(
                data.cleanup.workspaceRemoved ? ['rm -rf scratch/<run-prefix>'] : []
            );
            if(cleanupLines.length > 0 || failed.length > 0) {
                const cleanupEvs = timeline.filter(e => e.type === 'cleanup');
                const tVal = cleanupEvs.length > 0 ? cleanupEvs[0].t : (data.durationMs || 0);
                slides.push({
                    kind: 'terminal',
                    stepId: 'cleanup',
                    stepTitle: 'Teardown & Cleanup',
                    t: tVal,
                    durationMs: 0,
                    title: `Cleanup (${deleted.length} repos deleted)`,
                    description: `cleanup: Teardown completed (${data.cleanup.status || 'completed'}). Removed temporary remote repositories and scratch workspace.`,
                    hasError: failed.length > 0,
                    assertions: [],
                    commands: [{
                        cmd: cleanupLines.join(' && ') || 'cleanup',
                        cwdShort: 'workspace',
                        exitCode: failed.length > 0 ? 1 : 0,
                        durationMs: 0,
                        stdoutFormatted: cleanupEvs.map(e => e.message).join('\n'),
                        stderr: failed.length > 0 ? JSON.stringify(failed, null, 2) : ''
                    }]
                });
            }
        }

        return slides.map((s, idx) => ({...s, index: idx}));
    }

    static renderHtmlFromData(data) {
        const statusStr = String(data.status || 'unknown');
        const badgeColor = statusStr === 'passed' ? '#1a7f37' : (statusStr === 'failed' ? '#cf222e' : '#9a6700');
        const slides = Reporter.buildWalkthroughSlides(data);
        const browserCount = slides.filter(s => s.kind === 'browser').length;
        const terminalCount = slides.filter(s => s.kind === 'terminal').length;

        const failureBlock = data.failedStep ? `
            <div class="card failure-card">
                <h2>First Failure: ${escapeHtml(data.failedStep.id)} - ${escapeHtml(data.failedStep.title)}</h2>
                <p><strong>Message:</strong> ${escapeHtml(data.failedStep.message)}</p>
                <pre>${escapeHtml(data.failedStep.stack || '')}</pre>
            </div>
        ` : '';

        const repoRows = Object.entries(data.repos || {}).map(([key, info]) => {
            if(!info) {
                return '';
            }
            return `<tr>
                <td><code>${escapeHtml(key)}</code></td>
                <td>${escapeHtml(info.fullName || '')}</td>
                <td><a href="${escapeHtml(info.webUrl || '')}" target="_blank">${escapeHtml(info.webUrl || '')}</a></td>
                <td><code>${escapeHtml(info.localDir || '')}</code></td>
            </tr>`;
        }).join('');

        const stepOptions = [];
        const seenSteps = new Set();
        slides.forEach(s => {
            if(!seenSteps.has(s.stepId)) {
                seenSteps.add(s.stepId);
                stepOptions.push(`<option value="${escapeHtml(s.stepId)}">${escapeHtml(s.stepId)} (${s.index + 1})</option>`);
            }
        });

        const slideElements = slides.map((slide, idx) => {
            const total = slides.length;
            const kindLabel = slide.kind === 'browser' ? 'Browser' : 'Terminal CLI';
            const kindClass = slide.kind === 'browser' ? 'kind-browser' : 'kind-terminal';
            let mediaHtml = '';

            if(slide.kind === 'browser') {
                mediaHtml = `
                    <div class="browser-frame">
                        <div class="browser-frame__bar">
                            <span class="frame-dots" aria-hidden="true"><i></i><i></i><i></i></span>
                            <span class="browser-frame__url" title="${escapeHtml(slide.url)}">${escapeHtml(slide.url || slide.file)}</span>
                            <a class="browser-frame__open" href="${escapeHtml(slide.file)}" target="_blank">Open PNG</a>
                        </div>
                        <div class="browser-frame__viewport">
                            <a href="${escapeHtml(slide.file)}" target="_blank">
                                <img src="${escapeHtml(slide.file)}" alt="${escapeHtml(slide.caption)}" loading="${idx === 0 ? 'eager' : 'lazy'}"/>
                            </a>
                        </div>
                    </div>
                `;
            } else {
                const cmdBlocks = slide.commands.map(c => {
                    const exitClass = c.exitCode === 0 ? 'term-exit-ok' : 'term-exit-err';
                    const stdoutHtml = c.stdoutFormatted
                        ? `<pre class="terminal-frame__stdout">${escapeHtml(c.stdoutFormatted)}</pre>`
                        : '';
                    const stderrHtml = c.stderr
                        ? `<pre class="terminal-frame__stderr">${escapeHtml(c.stderr)}</pre>`
                        : '';
                    return `
                        <div class="terminal-frame__entry">
                            <div class="terminal-frame__cmdrow">
                                <span class="terminal-frame__prompt">${escapeHtml(c.cwdShort)} $</span>
                                <code class="terminal-frame__cmd">${escapeHtml(c.cmd)}</code>
                                <span class="terminal-frame__meta">
                                    <span class="${exitClass}">exit ${escapeHtml(c.exitCode)}</span>
                                    <span>${escapeHtml(formatDurationMs(c.durationMs))}</span>
                                </span>
                            </div>
                            ${stdoutHtml}
                            ${stderrHtml}
                        </div>
                    `;
                }).join('');

                mediaHtml = `
                    <div class="terminal-frame">
                        <div class="terminal-frame__bar">
                            <span class="frame-dots" aria-hidden="true"><i></i><i></i><i></i></span>
                            <span class="terminal-frame__title">zsh - ${escapeHtml(slide.title)}</span>
                            <span class="terminal-frame__badge">${slide.commands.length} ${slide.commands.length === 1 ? 'command' : 'commands'} | ${escapeHtml(formatDurationMs(slide.durationMs))}</span>
                        </div>
                        <div class="terminal-frame__body">${cmdBlocks}</div>
                    </div>
                `;
            }

            const assertItems = (slide.assertions || []).map(a => {
                const cls = a.passed ? 'assert-item pass' : 'assert-item fail';
                return `<li class="${cls}">${a.passed ? 'PASS' : 'FAIL'}: ${escapeHtml(a.label)}</li>`;
            }).join('');

            const markerName = `${slide.kind === 'browser' ? 'Browser' : 'CLI'}: ${slide.caption || slide.title}`;

            return `
                <div class="walkthrough__slide" role="group" aria-roledescription="slide" aria-label="${idx + 1} of ${total}" data-slide-index="${idx}" data-kind="${escapeHtml(slide.kind)}" data-step="${escapeHtml(slide.stepId)}" data-marker-name="${escapeHtml(markerName)}">
                    ${mediaHtml}
                    <div class="walkthrough__desc">
                        <div class="walkthrough__desc-meta">
                            <span class="pill ${kindClass}">${kindLabel}</span>
                            <span class="pill pill-step">${escapeHtml(slide.stepId)}</span>
                            <span class="walkthrough__time">+${escapeHtml(formatDurationMs(slide.t))}</span>
                        </div>
                        <h3 class="walkthrough__heading">${escapeHtml(slide.kind === 'browser' ? slide.caption : slide.title)}</h3>
                        <p class="walkthrough__summary">${escapeHtml(slide.description)}</p>
                        ${assertItems ? `<ul class="walkthrough__assertions">${assertItems}</ul>` : ''}
                    </div>
                </div>
            `;
        }).join('');

        const markerButtons = slides.map((slide, idx) => {
            const isCurrent = idx === 0 ? ' aria-current="true"' : '';
            const label = `${idx + 1}. ${slide.kind === 'browser' ? slide.caption : slide.title}`;
            if(slide.kind === 'browser') {
                return `
                    <button type="button" class="walkthrough__marker walkthrough__marker--browser" data-slide-index="${idx}" data-kind="browser" data-step="${escapeHtml(slide.stepId)}" aria-label="${escapeHtml(label)}" title="${escapeHtml(label)}"${isCurrent}>
                        <img src="${escapeHtml(slide.file)}" alt="" loading="lazy"/>
                        <span class="walkthrough__marker-num">#${idx + 1}</span>
                    </button>
                `;
            }
            return `
                <button type="button" class="walkthrough__marker walkthrough__marker--terminal" data-slide-index="${idx}" data-kind="terminal" data-step="${escapeHtml(slide.stepId)}" aria-label="${escapeHtml(label)}" title="${escapeHtml(label)}"${isCurrent}>
                    <span class="walkthrough__marker-glyph">&gt;_</span>
                    <span class="walkthrough__marker-label">${escapeHtml(slide.title)}</span>
                    <span class="walkthrough__marker-num">#${idx + 1}</span>
                </button>
            `;
        }).join('');

        const timelineRows = (data.timeline || []).map((ev, idx) => {
            const cmdBlock = ev.cmd ? `
                <details>
                    <summary>Command details (exit ${escapeHtml(ev.exitCode)}, cwd: ${escapeHtml(ev.cwd || '')})</summary>
                    ${ev.stdout ? `<div><strong>stdout:</strong><pre>${escapeHtml(ev.stdout)}</pre></div>` : ''}
                    ${ev.stderr ? `<div><strong>stderr:</strong><pre>${escapeHtml(ev.stderr)}</pre></div>` : ''}
                </details>
            ` : '';
            const shotBlock = ev.file ? `
                <div class="inline-shot">
                    <a href="${escapeHtml(ev.file)}" target="_blank">
                        <img src="${escapeHtml(ev.file)}" alt="${escapeHtml(ev.caption || ev.file)}" loading="lazy"/>
                    </a>
                    ${ev.url ? `<div class="shot-url">${escapeHtml(ev.url)}</div>` : ''}
                </div>
            ` : '';
            const errBlock = ev.stack && ev.type === 'step_fail' ? `<pre>${escapeHtml(ev.stack)}</pre>` : '';
            return `<tr class="ev-${escapeHtml(ev.type)}">
                <td class="col-num">${idx + 1}</td>
                <td class="col-time">+${escapeHtml(formatDurationMs(ev.t))}</td>
                <td class="col-type"><span class="pill pill-${escapeHtml(ev.type)}">${escapeHtml(ev.type)}</span></td>
                <td class="col-msg">
                    <div>${escapeHtml(ev.message)}</div>
                    ${cmdBlock}
                    ${shotBlock}
                    ${errBlock}
                </td>
            </tr>`;
        }).join('');

        const meta = data.meta || {};

        return `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8"/>
<title>MetaStackr E2E Report - ${escapeHtml(statusStr.toUpperCase())}</title>
<style>
    *, *::before, *::after { box-sizing: border-box; }
    body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; margin: 24px; background: #f6f8fa; color: #1f2328; }
    h1, h2 { margin-top: 0; }
    .banner { padding: 16px 20px; border-radius: 8px; color: #fff; background: ${badgeColor}; display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; gap: 16px; flex-wrap: wrap; }
    .card { background: #fff; border: 1px solid #d0d7de; border-radius: 8px; padding: 16px 20px; margin-bottom: 20px; }
    .failure-card { border-color: #cf222e; background: #fff8f8; }
    table { width: 100%; border-collapse: collapse; font-size: 13px; }
    th, td { text-align: left; padding: 8px 10px; border-bottom: 1px solid #eaeef2; vertical-align: top; }
    th { background: #f6f8fa; font-weight: 600; }
    pre { background: #f6f8fa; padding: 10px; border-radius: 6px; overflow-x: auto; font-size: 12px; margin: 6px 0; }
    code { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 12px; }
    .pill { display: inline-block; padding: 2px 8px; border-radius: 999px; font-size: 11px; font-weight: 600; background: #eaeef2; }
    .pill-step_pass, .pill-assert_pass { background: #dafbe1; color: #116329; }
    .pill-step_fail, .pill-assert_fail, .pill-command_error { background: #ffebe9; color: #82071e; }
    .pill-screenshot, .kind-browser { background: #ddf4ff; color: #0550ae; }
    .kind-terminal { background: #24292f; color: #f0f6fc; }
    .pill-step_start, .pill-step { background: #fff8c5; color: #6f4c00; }
    .inline-shot { margin-top: 8px; max-width: 480px; }
    .inline-shot img { max-width: 100%; border: 1px solid #d0d7de; border-radius: 4px; display: block; }
    .shot-url { font-size: 11px; color: #57606a; word-break: break-all; margin-top: 4px; }
    .meta-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr)); gap: 10px; font-size: 13px; }
    .visually-hidden { position: absolute; width: 1px; height: 1px; overflow: hidden; clip: rect(0 0 0 0); white-space: nowrap; }

    .walkthrough__header { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px; margin-bottom: 14px; }
    .walkthrough__toolbar { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; }
    .walkthrough__filters { display: inline-flex; border: 1px solid #d0d7de; border-radius: 6px; overflow: hidden; }
    .walkthrough__filter-btn { appearance: none; border: 0; border-right: 1px solid #d0d7de; background: #f6f8fa; color: #1f2328; padding: 6px 12px; min-height: 32px; font-size: 12px; font-weight: 600; cursor: pointer; }
    .walkthrough__filter-btn:last-child { border-right: 0; }
    .walkthrough__filter-btn[aria-pressed="true"] { background: #0969da; color: #fff; }
    .walkthrough__step-select { min-height: 32px; padding: 4px 8px; border: 1px solid #d0d7de; border-radius: 6px; background: #fff; color: #1f2328; font-size: 12px; max-width: 240px; }
    .walkthrough__counter { font-size: 13px; font-weight: 600; color: #57606a; min-width: 100px; text-align: right; }

    .walkthrough__viewport { position: relative; }
    .walkthrough__controls { display: flex; justify-content: space-between; align-items: center; gap: 8px; margin-bottom: 10px; }
    .walkthrough__nav-group { display: flex; gap: 8px; align-items: center; }
    .walkthrough__btn { appearance: none; border: 1px solid #8c959f; background: #fff; color: #1f2328; border-radius: 6px; padding: 6px 14px; min-width: 36px; min-height: 34px; font-size: 13px; font-weight: 600; cursor: pointer; touch-action: manipulation; }
    .walkthrough__btn:hover:not(:disabled) { background: #f3f4f6; border-color: #1f2328; }
    .walkthrough__btn:disabled { opacity: 0.42; cursor: not-allowed; }
    .walkthrough__btn:focus-visible, .walkthrough__filter-btn:focus-visible, .walkthrough__marker:focus-visible, .walkthrough__step-select:focus-visible { outline: 2px solid #0969da; outline-offset: 2px; }
    .walkthrough__hint { font-size: 12px; color: #57606a; }

    .walkthrough__track { display: flex; gap: 16px; overflow-x: auto; scroll-snap-type: x mandatory; overscroll-behavior-x: contain; touch-action: manipulation; padding-bottom: 6px; }
    @media (prefers-reduced-motion: no-preference) {
        .walkthrough__track { scroll-behavior: smooth; }
    }
    .walkthrough__slide { flex: 0 0 100%; scroll-snap-align: center; border: 1px solid #d0d7de; border-radius: 8px; background: #f6f8fa; overflow: hidden; display: flex; flex-direction: column; }
    .walkthrough__slide.is-hidden { display: none; }

    .browser-frame { background: #fff; display: flex; flex-direction: column; }
    .browser-frame__bar { display: flex; align-items: center; gap: 10px; padding: 8px 12px; background: #eaeef2; border-bottom: 1px solid #d0d7de; }
    .frame-dots { display: inline-flex; gap: 5px; flex-shrink: 0; }
    .frame-dots i { width: 10px; height: 10px; border-radius: 50%; display: block; background: #8c959f; }
    .frame-dots i:nth-child(1) { background: #ff5f56; }
    .frame-dots i:nth-child(2) { background: #ffbd2e; }
    .frame-dots i:nth-child(3) { background: #27c93f; }
    .browser-frame__url { flex: 1; background: #fff; border: 1px solid #d0d7de; border-radius: 4px; padding: 3px 8px; font-size: 12px; font-family: ui-monospace, SFMono-Regular, Menlo, monospace; color: #1f2328; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
    .browser-frame__open { font-size: 12px; font-weight: 600; color: #0969da; text-decoration: none; white-space: nowrap; }
    .browser-frame__viewport { background: #fff; max-height: 620px; overflow: auto; display: flex; justify-content: center; align-items: flex-start; padding: 8px; }
    .browser-frame__viewport img { max-width: 100%; height: auto; display: block; border: 1px solid #eaeef2; border-radius: 4px; }

    .terminal-frame { background: #0d1117; color: #e6edf3; display: flex; flex-direction: column; }
    .terminal-frame__bar { display: flex; align-items: center; justify-content: space-between; gap: 10px; padding: 9px 14px; background: #161b22; border-bottom: 1px solid #30363d; }
    .terminal-frame__title { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 12px; color: #e6edf3; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
    .terminal-frame__badge { font-size: 11px; color: #8b949e; white-space: nowrap; }
    .terminal-frame__body { padding: 14px 16px; min-height: 280px; max-height: 560px; overflow: auto; font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 12px; line-height: 1.5; }
    .terminal-frame__entry { padding-bottom: 12px; margin-bottom: 12px; border-bottom: 1px solid #21262d; }
    .terminal-frame__entry:last-child { padding-bottom: 0; margin-bottom: 0; border-bottom: 0; }
    .terminal-frame__cmdrow { display: flex; flex-wrap: wrap; align-items: baseline; gap: 8px; }
    .terminal-frame__prompt { color: #7ee787; font-weight: 700; }
    .terminal-frame__cmd { color: #79c0ff; word-break: break-all; font-size: 12.5px; }
    .terminal-frame__meta { margin-left: auto; display: inline-flex; gap: 8px; font-size: 11px; color: #8b949e; }
    .term-exit-ok { color: #7ee787; }
    .term-exit-err { color: #ff7b72; font-weight: 700; }
    .terminal-frame__stdout { background: #161b22; color: #d2dae2; border: 1px solid #30363d; margin: 8px 0 0; padding: 10px; border-radius: 6px; max-height: 260px; overflow: auto; }
    .terminal-frame__stderr { background: #2b1417; color: #ffb4ae; border: 1px solid #6e2930; margin: 8px 0 0; padding: 10px; border-radius: 6px; max-height: 180px; overflow: auto; }

    .walkthrough__desc { padding: 14px 16px; background: #fff; border-top: 1px solid #d0d7de; }
    .walkthrough__desc-meta { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; margin-bottom: 6px; }
    .walkthrough__time { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 12px; color: #57606a; }
    .walkthrough__heading { margin: 0 0 6px; font-size: 15px; }
    .walkthrough__summary { margin: 0; font-size: 13px; color: #1f2328; }
    .walkthrough__assertions { margin: 10px 0 0; padding-left: 18px; font-size: 12.5px; }
    .assert-item.pass { color: #116329; }
    .assert-item.fail { color: #82071e; font-weight: 600; }

    .walkthrough__markers { display: flex; gap: 8px; overflow-x: auto; padding: 12px 2px 4px; margin-top: 8px; border-top: 1px solid #eaeef2; }
    .walkthrough__marker { position: relative; flex: 0 0 auto; width: 108px; height: 68px; border: 2px solid #d0d7de; border-radius: 6px; background: #fff; padding: 2px; cursor: pointer; overflow: hidden; display: flex; flex-direction: column; justify-content: center; align-items: center; touch-action: manipulation; }
    .walkthrough__marker.is-hidden { display: none; }
    .walkthrough__marker--browser img { width: 100%; height: 100%; object-fit: cover; border-radius: 3px; display: block; }
    .walkthrough__marker--terminal { background: #0d1117; color: #e6edf3; padding: 6px; align-items: flex-start; justify-content: flex-start; }
    .walkthrough__marker-glyph { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; color: #7ee787; font-weight: 700; font-size: 12px; }
    .walkthrough__marker-label { font-size: 10px; line-height: 1.25; color: #c9d1d9; text-align: left; overflow: hidden; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; margin-top: 3px; }
    .walkthrough__marker-num { position: absolute; bottom: 3px; right: 4px; font-size: 10px; font-weight: 700; background: rgba(255, 255, 255, 0.9); color: #1f2328; padding: 1px 4px; border-radius: 3px; }
    .walkthrough__marker--terminal .walkthrough__marker-num { background: rgba(22, 27, 34, 0.9); color: #79c0ff; }
    .walkthrough__marker[aria-current="true"] { border-color: #0969da; border-width: 3px; box-shadow: 0 0 0 2px rgba(9, 105, 218, 0.25); transform: translateY(-2px); }
</style>
</head>
<body>
    <div class="banner">
        <div>
            <h1 style="margin:0;">MetaStackr E2E Report: ${escapeHtml(statusStr.toUpperCase())}</h1>
            <div>Provider: ${escapeHtml(meta.provider || '')} | Server: ${escapeHtml(meta.server || '')} | Prefix: ${escapeHtml(meta.prefix || '')}</div>
        </div>
        <div style="text-align:right;">
            <div><strong>Duration:</strong> ${escapeHtml(formatDurationMs(data.durationMs))}</div>
            <div><small>${escapeHtml(data.startedAt || '')}</small></div>
        </div>
    </div>
    ${failureBlock}
    <div class="card">
        <h2>Run Summary</h2>
        <div class="meta-grid">
            <div><strong>Provider:</strong> ${escapeHtml(meta.provider || '')}</div>
            <div><strong>GitHub Webhooks:</strong> ${escapeHtml(String(Boolean(meta.githubWebhooks)))}</div>
            <div><strong>Server:</strong> ${escapeHtml(meta.server || '')}</div>
            <div><strong>Owner:</strong> ${escapeHtml(meta.owner || '')}</div>
            <div><strong>Binary:</strong> <code>${escapeHtml(meta.binPath || '')}</code></div>
            <div><strong>Cleanup:</strong> ${escapeHtml(data.cleanup ? data.cleanup.status : 'pending')}</div>
            ${meta.tracePath ? `<div><strong>Playwright Trace:</strong> <code>npx playwright show-trace ${escapeHtml(meta.tracePath)}</code></div>` : ''}
        </div>
    </div>
    ${repoRows ? `
    <div class="card">
        <h2>Repositories</h2>
        <table>
            <thead><tr><th>Role</th><th>Full Name</th><th>Web URL</th><th>Local Dir</th></tr></thead>
            <tbody>${repoRows}</tbody>
        </table>
    </div>` : ''}
    ${slides.length > 0 ? `
    <section class="card walkthrough" aria-roledescription="carousel" aria-label="Visual walkthrough">
        <div class="walkthrough__header">
            <h2 style="margin:0;">Visual Walkthrough (${slides.length} frames: ${browserCount} browser, ${terminalCount} CLI)</h2>
            <div class="walkthrough__toolbar">
                <div class="walkthrough__filters" role="group" aria-label="Filter walkthrough frames">
                    <button type="button" class="walkthrough__filter-btn" data-filter="all" aria-pressed="true">All (${slides.length})</button>
                    <button type="button" class="walkthrough__filter-btn" data-filter="browser" aria-pressed="false">Browser (${browserCount})</button>
                    <button type="button" class="walkthrough__filter-btn" data-filter="terminal" aria-pressed="false">CLI (${terminalCount})</button>
                </div>
                <select class="walkthrough__step-select" id="walkthrough-step-jump" aria-label="Jump to step">
                    <option value="">Jump to step...</option>
                    ${stepOptions.join('')}
                </select>
                <div class="walkthrough__counter" id="walkthrough-counter">Slide 1 / ${slides.length}</div>
            </div>
        </div>
        <div class="walkthrough__viewport">
            <div class="walkthrough__controls">
                <div class="walkthrough__nav-group">
                    <button type="button" class="walkthrough__btn" id="walkthrough-prev" aria-label="Previous slide" disabled>&lt; Prev</button>
                    <button type="button" class="walkthrough__btn" id="walkthrough-next" aria-label="Next slide"${slides.length < 2 ? ' disabled' : ''}>Next &gt;</button>
                </div>
                <div class="walkthrough__hint">Use ArrowLeft / ArrowRight keys or click filmstrip frames below</div>
            </div>
            <div class="walkthrough__track" id="walkthrough-track" tabindex="0" role="group" aria-label="Walkthrough slides">
                ${slideElements}
            </div>
        </div>
        <p class="visually-hidden" id="walkthrough-status" role="status" aria-live="polite"></p>
        <nav class="walkthrough__markers" id="walkthrough-markers" aria-label="Choose a slide">
            ${markerButtons}
        </nav>
    </section>` : ''}
    <div class="card">
        <h2>Timeline (${(data.timeline || []).length} events)</h2>
        <table>
            <thead><tr><th>#</th><th>Time</th><th>Type</th><th>Details</th></tr></thead>
            <tbody>${timelineRows}</tbody>
        </table>
    </div>
    ${slides.length > 0 ? `
    <script type="module">
        const track = document.getElementById('walkthrough-track');
        const prevBtn = document.getElementById('walkthrough-prev');
        const nextBtn = document.getElementById('walkthrough-next');
        const counterEl = document.getElementById('walkthrough-counter');
        const statusEl = document.getElementById('walkthrough-status');
        const stepSelect = document.getElementById('walkthrough-step-jump');
        const allSlides = Array.from(track.querySelectorAll('.walkthrough__slide'));
        const allMarkers = Array.from(document.querySelectorAll('#walkthrough-markers .walkthrough__marker'));
        const filterBtns = Array.from(document.querySelectorAll('.walkthrough__filter-btn'));

        let activeFilter = 'all';
        let activePos = 0;
        let hasUserInteracted = false;

        function visibleSlides() {
            return allSlides.filter(el => !el.classList.contains('is-hidden'));
        }

        function visibleMarkers() {
            return allMarkers.filter(el => !el.classList.contains('is-hidden'));
        }

        function syncUiForPos(pos, announce = false) {
            const vis = visibleSlides();
            const markers = visibleMarkers();
            if(vis.length < 1) {
                counterEl.textContent = '0 / 0';
                prevBtn.disabled = true;
                nextBtn.disabled = true;
                return;
            }
            const clamped = Math.max(0, Math.min(pos, vis.length - 1));
            activePos = clamped;
            counterEl.textContent = \`Slide \${clamped + 1} / \${vis.length}\`;

            const prevWasDisabled = prevBtn.disabled;
            const nextWasDisabled = nextBtn.disabled;
            prevBtn.disabled = clamped < 1;
            nextBtn.disabled = clamped >= vis.length - 1;

            if(prevBtn.disabled && !prevWasDisabled && document.activeElement === prevBtn && !nextBtn.disabled) {
                nextBtn.focus();
            } else if(nextBtn.disabled && !nextWasDisabled && document.activeElement === nextBtn && !prevBtn.disabled) {
                prevBtn.focus();
            }

            allMarkers.forEach(m => m.removeAttribute('aria-current'));
            const activeMarker = markers[clamped];
            if(activeMarker) {
                activeMarker.setAttribute('aria-current', 'true');
                if(hasUserInteracted && activeMarker.scrollIntoView) {
                    activeMarker.scrollIntoView({block: 'nearest', inline: 'nearest'});
                }
            }

            if(announce && statusEl && vis[clamped]) {
                const name = vis[clamped].dataset.markerName || '';
                statusEl.textContent = \`Slide \${clamped + 1} of \${vis.length}: \${name}\`;
            }
        }

        function goToVisiblePos(pos, behavior = 'smooth') {
            const vis = visibleSlides();
            if(vis.length < 1) {
                return;
            }
            const clamped = Math.max(0, Math.min(pos, vis.length - 1));
            hasUserInteracted = true;
            const target = vis[clamped];
            const delta = target.offsetLeft - track.scrollLeft;
            track.scrollBy({left: delta, behavior});
            syncUiForPos(clamped, true);
        }

        function resolveClosestVisiblePos() {
            const vis = visibleSlides();
            if(vis.length < 1) {
                return 0;
            }
            const center = track.scrollLeft + (track.clientWidth / 2);
            let bestPos = 0;
            let bestDist = Infinity;
            vis.forEach((slide, idx) => {
                const slideCenter = slide.offsetLeft + (slide.offsetWidth / 2);
                const dist = Math.abs(slideCenter - center);
                if(dist < bestDist) {
                    bestDist = dist;
                    bestPos = idx;
                }
            });
            return bestPos;
        }

        function onSettledScroll() {
            const pos = resolveClosestVisiblePos();
            syncUiForPos(pos, hasUserInteracted);
        }

        if('onscrollend' in window) {
            track.addEventListener('scrollend', onSettledScroll);
        } else {
            let scrollTimer = null;
            track.addEventListener('scroll', () => {
                clearTimeout(scrollTimer);
                scrollTimer = setTimeout(onSettledScroll, 120);
            });
        }

        prevBtn.addEventListener('click', () => goToVisiblePos(activePos - 1));
        nextBtn.addEventListener('click', () => goToVisiblePos(activePos + 1));

        allMarkers.forEach(marker => {
            marker.addEventListener('click', () => {
                const origIdx = Number(marker.dataset.slideIndex);
                const vis = visibleSlides();
                const visPos = vis.findIndex(s => Number(s.dataset.slideIndex) === origIdx);
                if(visPos > -1) {
                    goToVisiblePos(visPos);
                }
            });
        });

        filterBtns.forEach(btn => {
            btn.addEventListener('click', () => {
                const filter = btn.dataset.filter;
                activeFilter = filter;
                filterBtns.forEach(b => b.setAttribute('aria-pressed', String(b === btn)));
                allSlides.forEach(s => {
                    const match = filter === 'all' || s.dataset.kind === filter;
                    s.classList.toggle('is-hidden', !match);
                });
                allMarkers.forEach(m => {
                    const match = filter === 'all' || m.dataset.kind === filter;
                    m.classList.toggle('is-hidden', !match);
                });
                track.scrollLeft = 0;
                syncUiForPos(0, false);
            });
        });

        if(stepSelect) {
            stepSelect.addEventListener('change', () => {
                const stepId = stepSelect.value;
                if(!stepId) {
                    return;
                }
                if(activeFilter !== 'all') {
                    const allBtn = filterBtns.find(b => b.dataset.filter === 'all');
                    allBtn && allBtn.click();
                }
                const vis = visibleSlides();
                const pos = vis.findIndex(s => s.dataset.step === stepId);
                if(pos > -1) {
                    goToVisiblePos(pos);
                }
            });
        }

        document.addEventListener('keydown', e => {
            const tag = document.activeElement ? document.activeElement.tagName : '';
            if(tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || tag === 'A' || tag === 'BUTTON') {
                return;
            }
            if(e.key === 'ArrowRight') {
                e.preventDefault();
                goToVisiblePos(activePos + 1);
            } else if(e.key === 'ArrowLeft') {
                e.preventDefault();
                goToVisiblePos(activePos - 1);
            } else if(e.key === 'Home') {
                e.preventDefault();
                goToVisiblePos(0);
            } else if(e.key === 'End') {
                e.preventDefault();
                goToVisiblePos(visibleSlides().length - 1);
            }
        });

        syncUiForPos(0, false);
    </script>` : ''}
</body>
</html>`;
    }

    _renderHtml() {
        return Reporter.renderHtmlFromData(this.toJSON());
    }
}

module.exports = {Reporter};

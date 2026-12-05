package com.metastackr.plugin

import com.intellij.openapi.project.Project
import java.io.BufferedReader
import java.io.File
import java.io.InputStreamReader

data class FileStatusItem(
    val path: String,
    val fullPath: String,
    val submodule: String?,
    val stagedCode: Char?,
    val unstagedCode: Char?,
    val isStaged: Boolean
)

data class SubmoduleStatusEntry(
    val path: String,
    val branch: String,
    val hasUncommitted: Boolean,
    val unpushedCommits: Int,
    val prNumber: Int?,
    val prStatus: String?
)

data class MetaStatusSummary(
    val branch: String,
    val hasUncommitted: Boolean,
    val unpushedCommits: Int,
    val metaPrNumber: Int?,
    val metaPrStatus: String?,
    val backendReachable: Boolean,
    val submodules: List<SubmoduleStatusEntry>,
    val error: String? = null
)

object MetaStackrUtil {

    fun isInitialized(project: Project): Boolean {
        val basePath = project.basePath ?: return false

        // 1. Check git config metastackr.initialized
        try {
            val out = execGit(project, listOf("config", "--get", "metastackr.initialized"), basePath)
            if (out.trim() == "true") return true
        } catch (e: Exception) {}

        // 2. Check AGENTS.md
        val agentsFile = File(basePath, "AGENTS.md")
        if (agentsFile.exists()) {
            val content = agentsFile.readText()
            if (content.contains("MetaStackr") || content.contains("git-meta") || content.contains("git meta")) {
                return true
            }
        }

        // 3. Check post-checkout hook
        val hookFile = File(basePath, ".git/hooks/post-checkout")
        if (hookFile.exists()) {
            val content = hookFile.readText()
            if (content.contains("git-meta") || content.contains("git meta")) {
                return true
            }
        }

        return false
    }

    fun hasSubmodules(project: Project): Boolean {
        val basePath = project.basePath ?: return false
        val gitmodules = File(basePath, ".gitmodules")
        return gitmodules.exists()
    }

    fun getSubmodules(project: Project): List<String> {
        val basePath = project.basePath ?: return emptyList()
        val gitmodules = File(basePath, ".gitmodules")
        if (!gitmodules.exists()) return emptyList()

        val paths = mutableListOf<String>()
        val regex = Regex("""path\s*=\s*(.+)""")
        gitmodules.readLines().forEach { line ->
            val match = regex.find(line.trim())
            if (match != null) {
                paths.add(match.groupValues[1].trim())
            }
        }
        return paths
    }

    fun execGit(project: Project, args: List<String>, workingDir: String? = null): String {
        val cwd = workingDir ?: project.basePath ?: return ""
        val cmd = mutableListOf("git")
        cmd.addAll(args)

        val process = ProcessBuilder(cmd)
            .directory(File(cwd))
            .redirectErrorStream(true)
            .start()

        val reader = BufferedReader(InputStreamReader(process.inputStream))
        val output = reader.readText()
        process.waitFor()
        return output
    }

    fun runGitMeta(project: Project, args: List<String>): String {
        val basePath = project.basePath ?: return ""
        val cmd = mutableListOf("git", "meta")
        cmd.addAll(args)
        cmd.add("--json")

        return try {
            val process = ProcessBuilder(cmd)
                .directory(File(basePath))
                .redirectErrorStream(true)
                .start()

            val reader = BufferedReader(InputStreamReader(process.inputStream))
            val output = reader.readText()
            process.waitFor()
            output
        } catch (e: Exception) {
            // Fallback to git-meta binary
            val fallbackCmd = mutableListOf("git-meta")
            fallbackCmd.addAll(args)
            fallbackCmd.add("--json")
            val process = ProcessBuilder(fallbackCmd)
                .directory(File(basePath))
                .redirectErrorStream(true)
                .start()
            val reader = BufferedReader(InputStreamReader(process.inputStream))
            val output = reader.readText()
            process.waitFor()
            output
        }
    }

    fun getAllWorktreeChanges(project: Project): Pair<List<FileStatusItem>, List<FileStatusItem>> {
        val basePath = project.basePath ?: return Pair(emptyList(), emptyList())
        val staged = mutableListOf<FileStatusItem>()
        val unstaged = mutableListOf<FileStatusItem>()

        val submodules = getSubmodules(project)

        // 1. Root changes (hide raw submodule pointer entries)
        parsePorcelain(basePath, null, submodules.toSet()).forEach { item ->
            if (item.stagedCode != null) staged.add(item)
            if (item.unstagedCode != null) unstaged.add(item)
        }

        // 2. Submodule changes
        for (sub in submodules) {
            val subDir = File(basePath, sub)
            if (subDir.exists()) {
                parsePorcelain(subDir.absolutePath, sub).forEach { item ->
                    if (item.stagedCode != null) staged.add(item)
                    if (item.unstagedCode != null) unstaged.add(item)
                }
            }
        }

        return Pair(staged, unstaged)
    }

    private fun parsePorcelain(
        cwd: String,
        submodule: String?,
        excludePaths: Set<String> = emptySet()
    ): List<FileStatusItem> {
        val items = mutableListOf<FileStatusItem>()
        val output = try {
            val process = ProcessBuilder("git", "status", "--porcelain=v1", "-u")
                .directory(File(cwd))
                .start()
            val reader = BufferedReader(InputStreamReader(process.inputStream))
            val text = reader.readText()
            process.waitFor()
            text
        } catch (e: Exception) {
            return emptyList()
        }

        output.lines().forEach { line ->
            if (line.length >= 3) {
                val stagedChar = line[0]
                val unstagedChar = line[1]
                var rawPath = line.substring(3).trim()
                if (rawPath.contains(" -> ")) {
                    rawPath = rawPath.split(" -> ")[1].trim()
                }
                if (rawPath.startsWith("\"") && rawPath.endsWith("\"")) {
                    rawPath = rawPath.substring(1, rawPath.length - 1)
                }

                if (excludePaths.contains(rawPath.trimEnd('/'))) {
                    return@forEach
                }

                val fullPath = File(cwd, rawPath).absolutePath
                val displayPath = if (submodule != null) "[$submodule] $rawPath" else rawPath

                val hasStaged = stagedChar != ' ' && stagedChar != '?'
                val hasUnstaged = unstagedChar != ' ' || stagedChar == '?'

                if (hasStaged) {
                    items.add(
                        FileStatusItem(
                            path = displayPath,
                            fullPath = fullPath,
                            submodule = submodule,
                            stagedCode = stagedChar,
                            unstagedCode = null,
                            isStaged = true
                        )
                    )
                }
                if (hasUnstaged) {
                    items.add(
                        FileStatusItem(
                            path = displayPath,
                            fullPath = fullPath,
                            submodule = submodule,
                            stagedCode = null,
                            unstagedCode = if (stagedChar == '?') '?' else unstagedChar,
                            isStaged = false
                        )
                    )
                }
            }
        }

        return items
    }

    fun parseStatusJson(json: String): MetaStatusSummary {
        val localBlock = extractDelimitedBlock(json, "local_status", '{', '}')
        if (localBlock == null) {
            val msg = extractStringField(json, "message") ?: "Status unavailable"
            return MetaStatusSummary(
                branch = "",
                hasUncommitted = false,
                unpushedCommits = 0,
                metaPrNumber = null,
                metaPrStatus = null,
                backendReachable = false,
                submodules = emptyList(),
                error = msg
            )
        }

        val remoteBlock = extractDelimitedBlock(json, "remote_pr", '{', '}')
        val metaPrBlock = remoteBlock?.let { extractDelimitedBlock(it, "MetaPR", '{', '}') }
        val backendReachable = remoteBlock?.let { extractBooleanField(it, "Reachable") } ?: false

        val childPrsByPath = mutableMapOf<String, Pair<Int, String>>()
        val childArray = metaPrBlock?.let { extractDelimitedBlock(it, "child_prs", '[', ']') }
        if (childArray != null) {
            for (obj in splitTopLevelObjects(childArray)) {
                val subPath = extractStringField(obj, "submodule_path") ?: continue
                val prNum = extractIntField(obj, "pr_number") ?: continue
                val prStatus = extractStringField(obj, "status") ?: "OPEN"
                childPrsByPath[subPath] = Pair(prNum, prStatus)
            }
        }

        val submodules = mutableListOf<SubmoduleStatusEntry>()
        val subArray = extractDelimitedBlock(localBlock, "submodules", '[', ']')
        if (subArray != null) {
            for (obj in splitTopLevelObjects(subArray)) {
                val subPath = extractStringField(obj, "path") ?: continue
                val subBranch = extractStringField(obj, "branch") ?: "detached"
                val subDirty = extractBooleanField(obj, "has_uncommitted") ?: false
                val subUnpushed = extractIntField(obj, "unpushed_commits") ?: 0
                val prInfo = childPrsByPath[subPath]
                submodules.add(
                    SubmoduleStatusEntry(
                        path = subPath,
                        branch = subBranch,
                        hasUncommitted = subDirty,
                        unpushedCommits = subUnpushed,
                        prNumber = prInfo?.first,
                        prStatus = prInfo?.second
                    )
                )
            }
        }

        val localHeader = stripBlock(stripBlock(localBlock, "submodules", '[', ']'), "remote_pr", '{', '}')
        val metaPrHeader = metaPrBlock?.let { stripBlock(it, "child_prs", '[', ']') }

        return MetaStatusSummary(
            branch = extractStringField(localHeader, "meta_branch") ?: "detached",
            hasUncommitted = extractBooleanField(localHeader, "has_uncommitted") ?: false,
            unpushedCommits = extractIntField(localHeader, "unpushed_commits") ?: 0,
            metaPrNumber = metaPrHeader?.let { extractIntField(it, "pr_number") },
            metaPrStatus = metaPrHeader?.let { extractStringField(it, "status") },
            backendReachable = backendReachable,
            submodules = submodules,
            error = null
        )
    }

    private fun extractDelimitedBlock(source: String, key: String, openChar: Char, closeChar: Char): String? {
        val keyRegex = Regex("\"${Regex.escape(key)}\"\\s*:")
        val match = keyRegex.find(source) ?: return null
        var idx = match.range.last + 1
        while (idx < source.length && source[idx].isWhitespace()) idx++
        if (idx >= source.length || source[idx] != openChar) return null

        var depth = 0
        var inString = false
        var escaped = false
        for (i in idx until source.length) {
            val ch = source[i]
            if (escaped) {
                escaped = false
                continue
            }
            if (ch == '\\' && inString) {
                escaped = true
                continue
            }
            if (ch == '"') {
                inString = !inString
                continue
            }
            if (!inString) {
                if (ch == openChar) depth++
                else if (ch == closeChar) {
                    depth--
                    if (depth == 0) return source.substring(idx, i + 1)
                }
            }
        }
        return null
    }

    private fun stripBlock(source: String, key: String, openChar: Char, closeChar: Char): String {
        val block = extractDelimitedBlock(source, key, openChar, closeChar) ?: return source
        return source.replace(block, "\"\"")
    }

    private fun splitTopLevelObjects(arrayJson: String): List<String> {
        val objects = mutableListOf<String>()
        var depth = 0
        var start = -1
        var inString = false
        var escaped = false

        for (i in arrayJson.indices) {
            val ch = arrayJson[i]
            if (escaped) {
                escaped = false
                continue
            }
            if (ch == '\\' && inString) {
                escaped = true
                continue
            }
            if (ch == '"') {
                inString = !inString
                continue
            }
            if (!inString) {
                if (ch == '{') {
                    if (depth == 0) start = i
                    depth++
                } else if (ch == '}') {
                    depth--
                    if (depth == 0 && start >= 0) {
                        objects.add(arrayJson.substring(start, i + 1))
                        start = -1
                    }
                }
            }
        }
        return objects
    }

    private fun extractStringField(source: String, key: String): String? {
        val match = Regex("\"${Regex.escape(key)}\"\\s*:\\s*\"((?:\\\\.|[^\"\\\\])*)\"").find(source)
        return match?.groupValues?.get(1)?.replace("\\\"", "\"")
    }

    private fun extractIntField(source: String, key: String): Int? {
        val match = Regex("\"${Regex.escape(key)}\"\\s*:\\s*(-?\\d+)").find(source)
        return match?.groupValues?.get(1)?.toIntOrNull()
    }

    private fun extractBooleanField(source: String, key: String): Boolean? {
        val match = Regex("\"${Regex.escape(key)}\"\\s*:\\s*(true|false)").find(source)
        return match?.groupValues?.get(1)?.toBooleanStrictOrNull()
    }
}

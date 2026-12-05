package com.metastackr.plugin

import com.intellij.openapi.application.ApplicationManager
import com.intellij.openapi.project.Project
import com.intellij.openapi.wm.ToolWindow
import com.intellij.openapi.wm.ToolWindowFactory
import com.intellij.ui.content.ContentFactory
import java.awt.BorderLayout
import javax.swing.*

class MetaToolWindowFactory : ToolWindowFactory {
    override fun shouldBeAvailable(project: Project): Boolean {
        return MetaStackrUtil.isInitialized(project)
    }

    override fun createToolWindowContent(project: Project, toolWindow: ToolWindow) {
        val panel = MetaToolWindowPanel(project)
        val contentFactory = ContentFactory.getInstance()
        val content = contentFactory.createContent(panel, "", false)
        toolWindow.contentManager.addContent(content)
    }
}

class MetaToolWindowPanel(private val project: Project) : JPanel(BorderLayout()) {
    private val headerLabel = JLabel("Branch: loading...")
    private val prLabel = JLabel("Meta PR: checking...")
    private val listModel = DefaultListModel<String>()
    private val submoduleList = JList(listModel)

    init {
        buildUI()
        refresh()
    }

    private fun buildUI() {
        val topBar = JPanel(BorderLayout(8, 0))
        topBar.border = BorderFactory.createEmptyBorder(6, 8, 6, 8)
        topBar.add(headerLabel, BorderLayout.WEST)

        val refreshBtn = JButton("Refresh")
        refreshBtn.addActionListener { refresh() }
        topBar.add(refreshBtn, BorderLayout.EAST)

        add(topBar, BorderLayout.NORTH)
        add(JScrollPane(submoduleList), BorderLayout.CENTER)

        prLabel.border = BorderFactory.createEmptyBorder(6, 8, 6, 8)
        add(prLabel, BorderLayout.SOUTH)
    }

    fun refresh() {
        if (!MetaStackrUtil.isInitialized(project)) {
            headerLabel.text = "MetaStackr is not initialized in this project"
            prLabel.text = ""
            listModel.clear()
            return
        }

        headerLabel.text = "Refreshing git meta status..."

        ApplicationManager.getApplication().executeOnPooledThread {
            val summary = try {
                val raw = MetaStackrUtil.runGitMeta(project, listOf("status"))
                MetaStackrUtil.parseStatusJson(raw)
            } catch (e: Exception) {
                MetaStatusSummary(
                    branch = "",
                    hasUncommitted = false,
                    unpushedCommits = 0,
                    metaPrNumber = null,
                    metaPrStatus = null,
                    backendReachable = false,
                    submodules = emptyList(),
                    error = e.message ?: "Failed to run git meta status"
                )
            }

            SwingUtilities.invokeLater {
                applySummary(summary)
            }
        }
    }

    private fun applySummary(summary: MetaStatusSummary) {
        listModel.clear()

        if (summary.error != null) {
            headerLabel.text = "Status unavailable"
            prLabel.text = summary.error
            return
        }

        val rootDrift = formatDrift(summary.hasUncommitted, summary.unpushedCommits)
        headerLabel.text = "Branch: ${summary.branch} ($rootDrift)"

        prLabel.text = when {
            summary.metaPrNumber != null -> "Meta PR #${summary.metaPrNumber} (${summary.metaPrStatus ?: "OPEN"})"
            !summary.backendReachable -> "Meta PR: Backend offline (showing local drift)"
            else -> "Meta PR: None for current branch"
        }

        if (summary.submodules.isEmpty()) {
            listModel.addElement("No tracked submodules found")
            return
        }

        summary.submodules.forEach { sub ->
            val drift = formatDrift(sub.hasUncommitted, sub.unpushedCommits)
            val prText = if (sub.prNumber != null) "PR #${sub.prNumber} (${sub.prStatus ?: "OPEN"})" else "no PR"
            listModel.addElement("${sub.path}  |  ${sub.branch}  |  $drift  |  $prText")
        }
    }

    private fun formatDrift(hasUncommitted: Boolean, unpushedCommits: Int): String {
        val parts = mutableListOf<String>()
        if (hasUncommitted) parts.add("dirty")
        if (unpushedCommits > 0) parts.add("$unpushedCommits unpushed")
        return if (parts.isEmpty()) "clean" else parts.joinToString(", ")
    }
}

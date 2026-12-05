package com.metastackr.plugin

import org.junit.jupiter.api.Assertions.*
import org.junit.jupiter.api.Test

class MetaStackrUtilTest {

    @Test
    fun testFileStatusItemDataClass() {
        val item = FileStatusItem(
            path = "sub1/file.txt",
            fullPath = "/path/to/sub1/file.txt",
            submodule = "sub1",
            stagedCode = 'M',
            unstagedCode = null,
            isStaged = true
        )

        assertEquals("sub1/file.txt", item.path)
        assertEquals("/path/to/sub1/file.txt", item.fullPath)
        assertEquals("sub1", item.submodule)
        assertEquals('M', item.stagedCode)
        assertNull(item.unstagedCode)
        assertTrue(item.isStaged)
    }

    @Test
    fun testGitmodulesRegexParsing() {
        val gitmodulesContent = """
            [submodule "sub1"]
                path = sub1
                url = https://github.com/owner/sub1.git
            [submodule "nested/sub2"]
                path = nested/sub2
                url = git@github.com:owner/sub2.git
        """.trimIndent()

        val paths = mutableListOf<String>()
        val regex = Regex("""path\s*=\s*(.+)""")
        gitmodulesContent.lines().forEach { line ->
            val match = regex.find(line.trim())
            if (match != null) {
                paths.add(match.groupValues[1].trim())
            }
        }

        assertEquals(2, paths.size)
        assertEquals("sub1", paths[0])
        assertEquals("nested/sub2", paths[1])
    }

    @Test
    fun testParseStatusJsonFullPayload() {
        val json = """
            {
              "success": true,
              "message": "",
              "data": {
                "local_status": {
                  "meta_repo_path": "/workspace/meta",
                  "meta_branch": "feat/auth",
                  "has_uncommitted": false,
                  "unpushed_commits": 1,
                  "submodules": [
                    {
                      "path": "sub/orders",
                      "branch": "feat/auth",
                      "has_uncommitted": true,
                      "unpushed_commits": 0,
                      "current_head_commit": "abc123"
                    },
                    {
                      "path": "sub/payments",
                      "branch": "feat/auth",
                      "has_uncommitted": false,
                      "unpushed_commits": 2,
                      "current_head_commit": "def456"
                    }
                  ]
                },
                "remote_pr": {
                  "MetaPR": {
                    "pr_number": 12,
                    "branch_name": "feat/auth",
                    "base_branch": "main",
                    "status": "OPEN",
                    "child_prs": [
                      {
                        "submodule_path": "sub/orders",
                        "repo_full_name": "org/orders",
                        "pr_number": 4,
                        "status": "MERGED"
                      }
                    ]
                  },
                  "Reachable": true
                }
              }
            }
        """.trimIndent()

        val summary = MetaStackrUtil.parseStatusJson(json)
        assertNull(summary.error)
        assertEquals("feat/auth", summary.branch)
        assertFalse(summary.hasUncommitted)
        assertEquals(1, summary.unpushedCommits)
        assertEquals(12, summary.metaPrNumber)
        assertEquals("OPEN", summary.metaPrStatus)
        assertTrue(summary.backendReachable)
        assertEquals(2, summary.submodules.size)
        assertEquals("sub/orders", summary.submodules[0].path)
        assertTrue(summary.submodules[0].hasUncommitted)
        assertEquals(4, summary.submodules[0].prNumber)
        assertEquals("MERGED", summary.submodules[0].prStatus)
        assertEquals("sub/payments", summary.submodules[1].path)
        assertEquals(2, summary.submodules[1].unpushedCommits)
        assertNull(summary.submodules[1].prNumber)
    }

    @Test
    fun testParseStatusJsonOfflineAndErrorPayloads() {
        val offlineJson = """
            {
              "success": true,
              "data": {
                "local_status": {
                  "meta_branch": "main",
                  "has_uncommitted": false,
                  "unpushed_commits": 0,
                  "submodules": []
                },
                "remote_pr": {
                  "MetaPR": null,
                  "Reachable": false
                }
              }
            }
        """.trimIndent()

        val offline = MetaStackrUtil.parseStatusJson(offlineJson)
        assertNull(offline.error)
        assertEquals("main", offline.branch)
        assertNull(offline.metaPrNumber)
        assertFalse(offline.backendReachable)

        val errJson = """{"success":false,"message":"not a git repository"}"""
        val err = MetaStackrUtil.parseStatusJson(errJson)
        assertEquals("not a git repository", err.error)
    }
}

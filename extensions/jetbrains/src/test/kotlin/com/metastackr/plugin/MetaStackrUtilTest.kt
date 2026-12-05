package com.metastackr.plugin

import org.junit.jupiter.api.Assertions.*
import org.junit.jupiter.api.Test
import java.io.File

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
}

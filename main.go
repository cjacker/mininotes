package main

import (
	"bytes"
	"flag"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"path/filepath"

	// 给chroma的html包设置别名：chromaHtml
	chromaHtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
	// 给goldmark的html包设置别名：goldmarkHtml
	goldmarkHtml "github.com/yuin/goldmark/renderer/html"
)

// Global variable to store the full path of note.md
var noteFilePath string

func init() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		panic(fmt.Sprintf("Failed to get user home directory: %v", err))
	}

	notesDir := filepath.Join(homeDir, ".mininotes")
	noteFilePath = filepath.Join(notesDir, "note.md")

	if err := os.MkdirAll(notesDir, 0755); err != nil {
		panic(fmt.Sprintf("Failed to create .mininotes directory: %v", err))
	}

	if _, err := os.Stat(noteFilePath); os.IsNotExist(err) {
		initialContent := "# MiniNotes\n\nThis is your mini notes file, you can edit and save it directly in the browser.\n\n## Usage\n- Click the \"Edit Notes\" button at the top of the page to enter edit mode\n- Click the \"Save Notes\" button after editing to take effect\n- Supports common Markdown syntax:\n  - Tables\n  | Header 1 | Header 2 |\n  |----------|----------|\n  | Content 1 | Content 2 |\n  - Strikethrough: ~~deleted content~~\n  - Code blocks with syntax highlighting:\n```go\npackage main\nimport \"fmt\"\nfunc main() {\n    fmt.Println(\"Hello MiniNotes!\")\n}\n```"
		if err := os.WriteFile(noteFilePath, []byte(initialContent), 0644); err != nil {
			panic(fmt.Sprintf("Failed to create note.md file: %v", err))
		}
		fmt.Printf("Initial note file created: %s\n", noteFilePath)
	} else if err != nil {
		panic(fmt.Sprintf("Failed to check note.md file: %v", err))
	}
}

// 完全修复的 Markdown 渲染函数
func renderMarkdown(content []byte) ([]byte, error) {
	// 1. 配置 goldmark 实例（修复所有接口/选项错误）
	md := goldmark.New(
		// 配置 HTML 渲染器选项（替代原错误的 NewRenderer 方式）
		goldmark.WithRendererOptions(
			goldmarkHtml.WithUnsafe(),    // 允许渲染原始 HTML
			goldmarkHtml.WithHardWraps(), // 换行符转为 <br>
			goldmarkHtml.WithXHTML(),     // 兼容 XHTML
		),
		goldmark.WithExtensions(
			extension.GFM, // 支持 GitHub Flavored Markdown（表格、删除线、任务列表等）
			// 配置代码高亮插件（修复 WithFormatter 未定义问题）
			highlighting.NewHighlighting(
				highlighting.WithStyle("github"), // 设置 GitHub 风格高亮
				highlighting.WithFormatOptions(
					// chroma 格式化器选项（修复 WithHighlightStyle 未定义）
					chromaHtml.WithLineNumbers(false), // 不显示行号
					chromaHtml.WithClasses(true),      // 使用 CSS 类（适配 github-markdown-css）
				),
			),
		),
	)

	// 2. 使用 bytes.Buffer 接收渲染结果（修复 io.Writer 不兼容问题）
	var buf bytes.Buffer
	if err := md.Convert(content, &buf); err != nil {
		return nil, fmt.Errorf("failed to render markdown: %w", err)
	}

	return buf.Bytes(), nil
}

// Index page handler
func indexHandler(w http.ResponseWriter, r *http.Request) {
	content, err := os.ReadFile(noteFilePath)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to read note file: %v", err), http.StatusInternalServerError)
		return
	}

	// 渲染 Markdown 为 HTML
	htmlContent, err := renderMarkdown(content)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	pageTemplate := `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>MiniNotes</title>
    <!-- GitHub 风格 Markdown 样式 -->
    <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/github-markdown-css/5.5.1/github-markdown.min.css">
    <!-- 代码高亮样式（匹配 GitHub） -->
    <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/highlight.js/11.9.0/styles/github.min.css">
    <style>
        .markdown-body { 
            box-sizing: border-box; 
            min-width: 200px; 
            max-width: 980px; 
            margin: 0 auto; 
            padding: 45px; 
            line-height: 1.6;
        }
        .header { 
            max-width: 980px; 
            margin: 20px auto; 
            padding: 0 20px; 
            display: flex; 
            justify-content: flex-end; 
        }
        .btn { 
            padding: 8px 16px; 
            background: #0366d6; 
            color: white; 
            border: none; 
            border-radius: 6px; 
            cursor: pointer; 
            text-decoration: none; 
            font-size: 14px;
        }
        .btn:hover { 
            background: #005cc5; 
        }
        /* 补充任务列表样式 */
        .markdown-body .task-list-item {
            list-style-type: none;
        }
        .markdown-body .task-list-item-checkbox {
            margin: 0 0.2em 0.25em -1.6em;
            vertical-align: middle;
        }
    </style>
</head>
<body>
    <div class="header">
        <a href="/edit" class="btn">Edit Notes</a>
    </div>
    <div class="markdown-body">
        {{.Content}}
    </div>
</body>
</html>
`

	tmpl, err := template.New("index").Parse(pageTemplate)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to parse template: %v", err), http.StatusInternalServerError)
		return
	}

	data := struct {
		Content template.HTML
	}{
		Content: template.HTML(htmlContent),
	}

	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, fmt.Sprintf("Failed to render page: %v", err), http.StatusInternalServerError)
	}
}

// Edit page handler
func editHandler(w http.ResponseWriter, r *http.Request) {
	content, err := os.ReadFile(noteFilePath)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to read note file: %v", err), http.StatusInternalServerError)
		return
	}

	editTemplate := `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>Edit MiniNotes</title>
    <style>
        .container { max-width: 980px; margin: 20px auto; padding: 0 20px; }
        .btn-group { margin-bottom: 15px; display: flex; gap: 10px; }
        .btn { padding: 8px 16px; background: #28a745; color: white; border: none; border-radius: 6px; cursor: pointer; font-size: 14px; }
        .btn-cancel { background: #6c757d; }
        .btn-date { background: #17a2b8; }
        .btn:hover { opacity: 0.9; }
        textarea { 
            width: 100%; 
            height: 700px; 
            padding: 15px; 
            border: 1px solid #ddd; 
            border-radius: 6px; 
            font-family: 'Consolas', 'Monaco', monospace; 
            font-size: 14px; 
            line-height: 1.6; 
            resize: vertical;
        }
        .hint { color: #666; font-size: 12px; margin-bottom: 8px; }
    </style>
</head>
<body>
    <div class="container">
        <form method="POST" action="/save">
            <div class="btn-group">
                <button type="submit" class="btn">Save Notes</button>
                <a href="/" class="btn btn-cancel">Cancel</a>
                <button type="button" class="btn btn-date" onclick="insertCurrentDate()">Insert Date</button>
            </div>
            <div class="hint">Supports GFM (Tables, Task Lists) and syntax highlighting for code blocks</div>
            <textarea name="content" id="noteContent" spellcheck="false">{{.Content}}</textarea>
        </form>
    </div>

    <script>
        function insertCurrentDate() {
            const textarea = document.getElementById('noteContent');
            const now = new Date();
            const weekDays = ['日', '一', '二', '三', '四', '五', '六'];
            const year = now.getFullYear();
            const month = String(now.getMonth() + 1).padStart(2, '0');
            const day = String(now.getDate()).padStart(2, '0');
            const weekDay = weekDays[now.getDay()];
            // 修复：使用字符串拼接替代模板字符串，转义换行符
            const dateStr ='# ' + year + '年 ' + month + '月 ' + day + '日 星期' + weekDay + '\n';
            // 拼接新内容：日期行 + 换行 + 原内容
            const newContent = dateStr + '\n' + textarea.value;
            
            // 替换文本并计算光标位置
            textarea.value = newContent;
            // 光标位置 = 日期字符串长度 + 1（第二行开头）
            const cursorPos = dateStr.length;
            
            // 设置光标位置
            textarea.focus();
            textarea.setSelectionRange(cursorPos, cursorPos);
        }
    </script>
</body>
</html>
`

	tmpl, err := template.New("edit").Parse(editTemplate)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to parse edit template: %v", err), http.StatusInternalServerError)
		return
	}

	data := struct {
		Content string
	}{
		Content: string(content),
	}

	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, fmt.Sprintf("Failed to render edit page: %v", err), http.StatusInternalServerError)
	}
}

// Save handler
func saveHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST method only", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, fmt.Sprintf("Failed to parse form: %v", err), http.StatusBadRequest)
		return
	}

	newContent := r.PostForm.Get("content")
	// 允许空内容（更灵活）
	if err := os.WriteFile(noteFilePath, []byte(newContent), 0644); err != nil {
		http.Error(w, fmt.Sprintf("Failed to save note: %v", err), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func main() {
	var port string
	flag.StringVar(&port, "port", "8080", "Specify the server port (default: 8080)")
	flag.StringVar(&port, "p", "8080", "Short flag for server port (default: 8080)")
	flag.Parse()

	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/edit", editHandler)
	http.HandleFunc("/save", saveHandler)

	listenAddr := fmt.Sprintf(":%s", port)
	fmt.Printf("MiniNotes service started, visit http://localhost%s to view/edit notes\n", listenAddr)
	fmt.Printf("Note file path: %s\n", noteFilePath)
	if err := http.ListenAndServe(listenAddr, nil); err != nil {
		panic(fmt.Sprintf("Failed to start HTTP server: %v", err))
	}
}

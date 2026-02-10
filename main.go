package main

import (
	"flag"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"path/filepath"

	"github.com/russross/blackfriday/v2"
)

// Global variable to store the full path of note.md
var noteFilePath string

// Initialize function: check and create directory/file, initialize file path
func init() {
	// Get user home directory
	homeDir, err := os.UserHomeDir()
	if err != nil {
		panic(fmt.Sprintf("Failed to get user home directory: %v", err))
	}

	// Concatenate .mininotes directory path
	notesDir := filepath.Join(homeDir, ".mininotes")
	// Concatenate note.md file path
	noteFilePath = filepath.Join(notesDir, "note.md")

	// Check and create .mininotes directory (create if not exists, permission 0755)
	if err := os.MkdirAll(notesDir, 0755); err != nil {
		panic(fmt.Sprintf("Failed to create .mininotes directory: %v", err))
	}

	// Check if note.md exists, create and write initial content if not
	if _, err := os.Stat(noteFilePath); os.IsNotExist(err) {
		initialContent := "# MiniNotes\n\nThis is your mini notes file, you can edit and save it directly in the browser.\n\n## Usage\n- Click the \"Edit Notes\" button at the top of the page to enter edit mode\n- Click the \"Save Notes\" button after editing to take effect\n- Supports common Markdown syntax:\n  - Tables\n  | Header 1 | Header 2 |\n  |----------|----------|\n  | Content 1 | Content 2 |\n  - Strikethrough: ~~deleted content~~\n  - Code blocks, lists, headings, etc."
		if err := os.WriteFile(noteFilePath, []byte(initialContent), 0644); err != nil {
			panic(fmt.Sprintf("Failed to create note.md file: %v", err))
		}
		fmt.Printf("Initial note file created: %s\n", noteFilePath)
	} else if err != nil {
		panic(fmt.Sprintf("Failed to check note.md file: %v", err))
	}
}

// Index page handler: render Markdown to HTML with blackfriday v2 (close to GitHub style)
func indexHandler(w http.ResponseWriter, r *http.Request) {
	// Read note.md content
	content, err := os.ReadFile(noteFilePath)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to read note file: %v", err), http.StatusInternalServerError)
		return
	}

	// Core configuration: correct rendering parameters for blackfriday v2
	extensions := blackfriday.CommonExtensions
	renderer := blackfriday.NewHTMLRenderer(blackfriday.HTMLRendererParameters{
		Flags: blackfriday.HTMLFlagsNone,
	})
	htmlContent := blackfriday.Run(content,
		blackfriday.WithExtensions(extensions),
		blackfriday.WithRenderer(renderer),
	)

	// Page template: keep GitHub-style CSS
	pageTemplate := `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>MiniNotes</title>
    <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/github-markdown-css/5.5.1/github-markdown.min.css">
    <style>
        .markdown-body { box-sizing: border-box; min-width: 200px; max-width: 980px; margin: 0 auto; padding: 45px; }
        .header { max-width: 980px; margin: 20px auto; padding: 0 20px; display: flex; justify-content: flex-end; }
        .btn { padding: 8px 16px; background: #0366d6; color: white; border: none; border-radius: 6px; cursor: pointer; text-decoration: none; }
        .btn:hover { background: #005cc5; }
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

	// Parse and execute template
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

// Edit page handler: display edit box (buttons moved to top)
func editHandler(w http.ResponseWriter, r *http.Request) {
	// Read original note.md content
	content, err := os.ReadFile(noteFilePath)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to read note file: %v", err), http.StatusInternalServerError)
		return
	}

	// Edit page template: buttons moved above textarea, optimized spacing
	editTemplate := `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>Edit MiniNotes</title>
    <style>
        .container { max-width: 980px; margin: 20px auto; padding: 0 20px; }
        .btn-group { margin-bottom: 15px; } /* Add spacing between button group and textarea */
        .btn { padding: 8px 16px; background: #28a745; color: white; border: none; border-radius: 6px; cursor: pointer; margin-right: 10px; }
        .btn-cancel { background: #6c757d; }
        .btn:hover { opacity: 0.9; }
        textarea { width: 100%; height: 600px; padding: 10px; border: 1px solid #ddd; border-radius: 6px; font-family: monospace; font-size: 14px; }
    </style>
</head>
<body>
    <div class="container">
        <form method="POST" action="/save">
            <!-- Buttons moved above textarea -->
            <div class="btn-group">
                <button type="submit" class="btn">Save Notes</button>
                <a href="/" class="btn btn-cancel">Cancel</a>
            </div>
            <textarea name="content">{{.Content}}</textarea>
        </form>
    </div>
</body>
</html>
`

	// Parse and execute edit template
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

// Save handler: receive edited content and write to file
func saveHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow POST method
	if r.Method != http.MethodPost {
		http.Error(w, "POST method only", http.StatusMethodNotAllowed)
		return
	}

	// Parse form data
	if err := r.ParseForm(); err != nil {
		http.Error(w, fmt.Sprintf("Failed to parse form: %v", err), http.StatusBadRequest)
		return
	}

	// Get edited content
	newContent := r.PostForm.Get("content")
	if newContent == "" {
		http.Error(w, "Note content cannot be empty", http.StatusBadRequest)
		return
	}

	// Write new content to note.md
	if err := os.WriteFile(noteFilePath, []byte(newContent), 0644); err != nil {
		http.Error(w, fmt.Sprintf("Failed to save note: %v", err), http.StatusInternalServerError)
		return
	}

	// Redirect to index page after successful save
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func main() {
	// Define command line flags for port (support both -p and --port)
	var port string
	flag.StringVar(&port, "port", "8080", "Specify the server port (default: 8080)")
	flag.StringVar(&port, "p", "8080", "Short flag for server port (default: 8080)")
	flag.Parse()

	// Register routes
	http.HandleFunc("/", indexHandler)    // Index page: render Markdown
	http.HandleFunc("/edit", editHandler) // Edit page: display edit box
	http.HandleFunc("/save", saveHandler) // Save endpoint: save edited content

	// Start HTTP server
	listenAddr := fmt.Sprintf(":%s", port)
	fmt.Printf("MiniNotes service started, visit http://localhost%s to view/edit notes\n", listenAddr)
	fmt.Printf("Note file path: %s\n", noteFilePath)
	fmt.Printf("Use --port or -p to specify your port number, default to 8080\n")
	if err := http.ListenAndServe(listenAddr, nil); err != nil {
		panic(fmt.Sprintf("Failed to start HTTP server: %v", err))
	}
}

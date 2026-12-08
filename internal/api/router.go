package api

import (
	"net/http"

	"epicorg/internal/orgfile"
)

// Register sets up API routes on the given mux. defaultFile, if non-empty,
// is reported to the frontend as the file to open automatically on startup.
func Register(mux *http.ServeMux, store *orgfile.Store, onSave func(), defaultFile string) {
	h := &handlers{store: store, onSave: onSave, defaultFile: defaultFile}

	mux.HandleFunc("/api/files", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.listFiles(w, r)
		case http.MethodPost:
			h.createFile(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Delete/rename a file. Separate from /api/files above, which is the
	// exact-match list/create route — this is a prefix route for
	// operations on one specific file.
	mux.HandleFunc("/api/files/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodDelete:
			h.deleteFile(w, r)
		case http.MethodPut:
			h.renameFile(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/doc/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.getDoc(w, r)
		case http.MethodPut, http.MethodPost: // POST for sendBeacon compatibility
			h.putDoc(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Raw, unparsed file content — used to preview files (e.g. Markdown
	// search results) that the org-file loader would mis-parse.
	mux.HandleFunc("/api/raw", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.getRawFile(w, r)
	})

	// Fetches a pasted URL server-side and returns its <title>, so link
	// paste can label the link with the page title, not just the hostname.
	mux.HandleFunc("/api/url-title", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.getURLTitle(w, r)
	})

	// Lightweight disk-hash probe used by the frontend to detect external
	// edits while idle, without paying the cost of a full reload.
	mux.HandleFunc("/api/hash/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.diskHash(w, r)
	})

	// Stateless conversions backing text mode: nodes<->raw org text, with
	// no disk access. Both POST-only since they take a body.
	mux.HandleFunc("/api/render", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.renderText(w, r)
	})
	mux.HandleFunc("/api/parse", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.parseText(w, r)
	})

	// Serve image files from the workspace directory for inline display.
	mux.HandleFunc("/api/media/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.serveMedia(w, r)
	})

	// Copies an image into a workspace directory — used by the slide
	// background picker when the chosen photo lives outside the current
	// note's folder (see copyMediaFile).
	mux.HandleFunc("/api/copyimage", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.copyMediaFile(w, r)
	})

	// Opens a local file path with xdg-open (system default handler).
	mux.HandleFunc("/api/open", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.openPath(w, r)
	})

	// Favorites are workspace-level (shared across whoever opens this
	// directory), unlike Recent Files which lives in the browser's
	// localStorage.
	mux.HandleFunc("/api/favorites", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.getFavorites(w, r)
		case http.MethodPut:
			h.setFavorite(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/api/favorites/reorder", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.reorderFavorites(w, r)
	})

	// Global bookmarks — persisted to ~/.config/epicorg/bookmarks.json,
	// visible across all files.
	mux.HandleFunc("/api/global-bookmarks", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.getGlobalBookmarks(w, r)
		case http.MethodPut:
			h.putGlobalBookmarks(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Org-based bookmark list — persisted to Bookmarks.org in the workspace dir.
	mux.HandleFunc("/api/bookmarks", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.getOrgBookmarks(w, r)
		case http.MethodPut:
			h.putOrgBookmarks(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Home directory management and filesystem browsing.
	mux.HandleFunc("/api/homedir", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.getHomeDir(w, r)
		case http.MethodPost:
			h.setHomeDir(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	// Journal directory — independent of home folder, persists globally.
	mux.HandleFunc("/api/journaldir", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.getJournalDir(w, r)
		case http.MethodPost:
			h.setJournalDir(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	// Versioning/backups — how many numbered backups (name.~N~) are kept per file.
	mux.HandleFunc("/api/backupsettings", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.getBackupSettings(w, r)
		case http.MethodPost:
			h.setBackupSettings(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	// Tag list file — the specific .org file used as the tag list, persists globally.
	mux.HandleFunc("/api/taglistfile", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.getTagListFile(w, r)
		case http.MethodPost:
			h.setTagListFile(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	// Bookmark list file — the specific .org file used as the bookmark list, persists globally.
	mux.HandleFunc("/api/bookmarklistfile", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.getBookmarkListFile(w, r)
		case http.MethodPost:
			h.setBookmarkListFile(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/api/browse", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.browseDir(w, r)
	})

	// Wiki-links: list all notes with titles for the link picker.
	mux.HandleFunc("/api/wikilinks", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.wikiLinks(w, r)
	})

	// Backlinks: find all nodes that reference a given note title via [[title]].
	mux.HandleFunc("/api/backlinks", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.backlinks(w, r)
	})

	// Unlinked mentions: find nodes that mention the title as plain text without a formal link.
	mux.HandleFunc("/api/unlinked", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.unlinkedMentions(w, r)
	})

	// Transclusion: resolve a :TRANSCLUDE: reference to its source node's content.
	mux.HandleFunc("/api/transclude", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.transclude(w, r)
	})

	// Full-text search — scans all .org files for nodes matching a query.
	mux.HandleFunc("/api/search/text", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.searchText(w, r)
	})

	// Tag search — scans all .org files for nodes with a given tag.
	mux.HandleFunc("/api/search/tag", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.searchTag(w, r)
	})

	// Global tags — persisted to ~/.config/epicorg/tags.json.
	mux.HandleFunc("/api/global-tags", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.getGlobalTags(w, r)
		case http.MethodPut:
			h.putGlobalTags(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Rename a tag across all .org files in the workspace.
	mux.HandleFunc("/api/rename-tag", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.renameTag(w, r)
	})

	// Workspace config — defines which folders are included/excluded from listing and search.
	mux.HandleFunc("/api/workspace", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.getWorkspace(w, r)
		case http.MethodPut:
			h.putWorkspace(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Saved workspace profiles — named presets bundling home dir, tag list,
	// bookmark list, journal dir, and home file, for switching between
	// entirely separate working contexts.
	mux.HandleFunc("/api/saved-workspaces", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.getSavedWorkspaces(w, r)
		case http.MethodPut:
			h.putSavedWorkspaces(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Saved views — named split-pane layouts (which file is in the primary
	// pane, and which file + split ratio in the second pane if it was
	// open), for restoring "the same two files in the same panes" later.
	mux.HandleFunc("/api/saved-views", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.getSavedViews(w, r)
		case http.MethodPut:
			h.putSavedViews(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Workspace-wide agenda scan — returns all nodes with SCHEDULED or DEADLINE across all files.
	mux.HandleFunc("/api/agenda", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.getAgenda(w, r)
	})

	// Workspace-wide TODO scan — returns all nodes with a non-empty status keyword across all files.
	mux.HandleFunc("/api/todos", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.getTodos(w, r)
	})

	// Daily journal files — stored in journal/ subdirectory in org-agenda format.
	mux.HandleFunc("/api/journal", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.listJournalFiles(w, r)
		case http.MethodPost:
			h.createTodayJournal(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
}

# Clot

> A fast, keyboard-first Markdown note-taking application for the terminal.

Clot is a lightweight terminal note-taking application built with the Charm ecosystem. It lets you create, edit, and manage Markdown notes without leaving your terminal, combining speed with a clean, distraction-free interface.

---

## Images

<p align="center">
  <img src="clot.png" alt="Home Screen" width="800"/>
</p>


---

## Features

- Fast, keyboard-driven workflow
- Create and edit Markdown (`.md`) notes
- Browse existing notes from within the app
- Clean terminal UI built with Lip Gloss
- Instant saving
- Lightweight with zero unnecessary dependencies
- Standard Markdown files that work with any editor

---

## Keyboard Shortcuts

| Shortcut | Action |
|-----------|--------|
| `Ctrl + N` | Create a new note |
| `Ctrl + L` | View all notes |
| `Ctrl + S` | Save current note |
| `Esc` | Return to notes list |
| `Ctrl + Q` | Quit |

---

## Tech Stack

- **Go**
- **Bubble Tea v2**
- **Bubbles**
- **Lip Gloss**

---

## Notes

Every note is stored as a plain Markdown file.

This means your notes are:

- Easy to version with Git
- Compatible with any Markdown editor
- Portable across platforms
- Future-proof

---

## Installation

```bash
git clone https://github.com/<your-username>/clot.git
cd clot

go mod download
go run .
```

Or build it yourself:

```bash
go build -o clot
./clot
```

---

## Why Clot?

Clot is designed for people who spend most of their time in the terminal. Instead of switching to a separate notes application, you can capture ideas, meeting notes, TODOs, or documentation directly from your shell.

The focus is on speed, simplicity, and Markdown.

---

## Roadmap

- [ ] Search notes
- [ ] Tags
- [ ] Fuzzy finder
- [ ] Multiple themes
- [ ] Vim keybindings
- [ ] Markdown preview
- [ ] Config file
- [ ] Recent notes

---

<p align="center">
Made with Go, Bubble Tea, Bubbles, and Lip Gloss.
</p>

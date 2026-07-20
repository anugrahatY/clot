package main

import (
	"fmt"
	"log"
	"os"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type model struct {
	newFile        textinput.Model
	isInputVisivle bool
	currentFile    *os.File
	noteTextArea   textarea.Model
	list           list.Model
	showingList    bool
}

type item struct {
	title, desc string
}

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.desc }
func (i item) FilterValue() string { return i.title }

var (
	vaultDir string
	docStyle = lipgloss.NewStyle().Margin(1, 2)
)

func init() {
	homedir, err := os.UserHomeDir()
	if err != nil {
		log.Fatal("unablr to det home dir")
	}
	vaultDir = fmt.Sprintf("%s/.clotNotes", homedir)
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v)

	case tea.KeyPressMsg:
		switch msg.String() {

		case "ctrl+c", "q":
			return m, tea.Quit
		case "esc":
			if m.isInputVisivle{
				m.isInputVisivle = false
			}
			if m.currentFile != nil {
				m.noteTextArea.SetValue("")
				m.currentFile = nil
			}
			if m.showingList{
				if m.list.FilterState() == list.Filtering{
					break
				}
				m.showingList = false
			}
		case "ctrl+l":
			noteList := listFiles()
			m.list.SetItems(noteList)
			m.showingList = true
			return m,nil

		case "ctrl+n":
			m.isInputVisivle = true
			return m, nil

		case "ctrl+w":

			if m.currentFile == nil {
				break
			}

			if err := m.currentFile.Truncate(0); err != nil {
				fmt.Println("cannot save")
				return m, nil
			}

			if _, err := m.currentFile.Seek(0, 0); err != nil {
				fmt.Println("cannot save")
				return m, nil
			}

			if _, err := m.currentFile.WriteString(m.noteTextArea.Value()); err != nil {
				fmt.Println("cannot save")
				return m, nil
			}

			if err := m.currentFile.Close(); err != nil {
				fmt.Println("cannot Close")
			}

			m.currentFile = nil
			m.noteTextArea.SetValue("")

			return m, nil

		case "enter":

			if m.currentFile != nil {
				break
			}
			if m.showingList{
				item,ok := m.list.SelectedItem().(item)
				if ok {
					filepath := fmt.Sprintf("%s/%s",vaultDir,item.title)
					content , err := os.ReadFile(filepath)
					if err != nil{
						log.Printf("error reading file : %v",err)
						return m,nil
					}
					m.noteTextArea.SetValue(string(content))
					
					f,err := os.OpenFile(filepath,os.O_RDWR,644)
					if err!=nil{
						log.Printf("error reading file : %v",err)
						return m,nil
					}
					m.currentFile = f
					m.showingList = false
				}
				return m,nil
			}

			filename := m.newFile.Value()
			if filename != "" {
				filepath := fmt.Sprintf("%s/%s.md", vaultDir, filename)
				if _, err := os.Stat(filepath); err == nil {
					return m, nil
				}

				f, err := os.Create(filepath)
				if err != nil {
					log.Fatalf("%v", err)
				}

				m.currentFile = f
				m.isInputVisivle = false
				m.newFile.SetValue("")

			}
			return m, nil

		}
	}

	if m.isInputVisivle {
		m.newFile, cmd = m.newFile.Update(msg)
	}
	if m.currentFile != nil {
		m.noteTextArea, cmd = m.noteTextArea.Update(msg)
	}
	if m.showingList{
		m.list,cmd = m.list.Update(msg)
	}
	return m, cmd
}

func (m model) View() tea.View {

	var style = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FAFAFA")).
		Background(lipgloss.Color("#7D56F4")).
		Align(lipgloss.Center).
		Padding(0,10)

	title := style.Render("Welcome to Clot")
	view := ""

	if m.isInputVisivle {
		view = m.newFile.View()
	}

	if m.currentFile != nil {
		view = m.noteTextArea.View()
	}

	if m.showingList {
		view = m.list.View()
	}

	help := "Ctrl+N: new file · Ctrl+L: list · Esc: back · Ctrl+S: save · Ctrl+Q: quit"
	sp := fmt.Sprintf("%s\n\n%s\n\n%s", title, view, help)

	return tea.NewView(sp)
}

func InitModel() model {

	err := os.MkdirAll(vaultDir, 0750)
	if err != nil {
		log.Fatal(err)
	}

	ti := textinput.New()
	ti.Placeholder = "Enter title of Note"
	ti.SetVirtualCursor(true)
	ti.Focus()
	ti.CharLimit = 156
	ti.SetWidth(20)

	ta := textarea.New()
	ta.Placeholder = "Start Writing..."
	ta.SetVirtualCursor(true)
	ta.SetStyles(textarea.DefaultStyles(true))
	ta.Focus()

	noteList := listFiles()
	finalList := list.New(noteList, list.NewDefaultDelegate(), 0, 0)
	finalList.Title = "All Notes"
	finalList.Styles.Title = lipgloss.NewStyle().
	Foreground(lipgloss.Color("16")).
	Background(lipgloss.Color("254")).
	Padding(0,1)

	return model{
		newFile:        ti,
		isInputVisivle: false,
		noteTextArea:   ta,
		list: 					finalList,
	}

}

func main() {
	p := tea.NewProgram(InitModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("There's been an error: %v", err)
		os.Exit(1)
	}
}

func listFiles() []list.Item  {
	
	items := make( []list.Item,0)
	entries,err := os.ReadDir(vaultDir)

	if err!=nil{
		fmt.Println("error loading Notes")
	}

	for _,entry := range entries{

		if !entry.IsDir(){
			info,err := entry.Info()
			if err!=nil{
				fmt.Println("hmm")
			}
			modtime := info.ModTime().Format("2006-01-02 15:04")
			items = append(items, item{
				title: entry.Name(),
				desc: fmt.Sprintf("Modified : %s",modtime),
			})

		}
	}
	return items
}

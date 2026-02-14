package main

import (
	"fmt"
	"strings"

	"github.com/Megatherium/petrock/rotor"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/sahilm/fuzzy"
)

type mode int

const (
	modeNormal mode = iota
	modeFilter
	modeSearch
)

type model struct {
	rotors        []rotor.Model
	originalItems [][]rotor.Item
	selectedRotor int
	output        string

	filterInputs []*textinput.Model
	searchInputs []*textinput.Model
	mode         mode

	notFound bool
}

func initialModel() model {
	alphaItems := make([]rotor.Item, 26)
	for i := range 26 {
		alphaItems[i] = rotor.StringItem(string(rune('A' + i)))
	}

	numItems := make([]rotor.Item, 10)
	for i := range 10 {
		numItems[i] = rotor.StringItem(string(rune('0' + i)))
	}

	specialItems := []rotor.Item{
		rotor.StringItem("!"),
		rotor.StringItem("@"),
		rotor.StringItem("#"),
		rotor.StringItem("$"),
		rotor.StringItem("%"),
		rotor.StringItem("^"),
		rotor.StringItem("&"),
		rotor.StringItem("*"),
		rotor.StringItem("("),
		rotor.StringItem(")"),
	}

	mcrItems := []rotor.Item{
		rotor.StringItem("When"),
		rotor.StringItem("I"),
		rotor.StringItem("was"),
		rotor.StringItem("a"),
		rotor.StringItem("young"),
		rotor.StringItem("boy"),
		rotor.StringItem("my"),
		rotor.StringItem("father"),
		rotor.StringItem("took"),
		rotor.StringItem("me"),
		rotor.StringItem("in"),
		rotor.StringItem("to"),
		rotor.StringItem("the"),
		rotor.StringItem("city"),
		rotor.StringItem("to"),
		rotor.StringItem("see"),
		rotor.StringItem("a"),
		rotor.StringItem("marching"),
		rotor.StringItem("band"),
	}

	allItems := [][]rotor.Item{alphaItems, numItems, specialItems, mcrItems}

	rotors := make([]rotor.Model, 4)
	rotors[0] = newRotor(alphaItems, "#ff6b6b", "#1a1a2e")
	rotors[1] = newRotor(numItems, "#4ecdc4", "#0d1b2a")
	rotors[2] = newRotor(specialItems, "#f7dc6f", "#2d132c")
	rotors[3] = newRotor(mcrItems, "#22bb77", "#1a3a2c")

	filterInputs := make([]*textinput.Model, 4)
	searchInputs := make([]*textinput.Model, 4)
	for i := range 4 {
		fi := newFilterInput()
		si := newSearchInput()
		filterInputs[i] = &fi
		searchInputs[i] = &si
	}

	return model{
		rotors:        rotors,
		originalItems: allItems,
		filterInputs:  filterInputs,
		searchInputs:  searchInputs,
		mode:          modeNormal,
	}
}

func newRotor(items []rotor.Item, fgColor, bgColor string) rotor.Model {
	r := rotor.New(items, 5)
	r.SetForegroundColor(lipgloss.Color(fgColor))
	r.SetBackgroundColor(lipgloss.Color(bgColor))
	r.SetSelectedForegroundColor(lipgloss.Color("#000000"))
	r.SetSelectedBackgroundColor(lipgloss.Color(fgColor))
	r.ForegroundShading = true
	r.BackgroundShading = true
	return r
}

func newFilterInput() textinput.Model {
	ti := textinput.New()
	ti.Prompt = "filter: "
	ti.PromptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#87ceeb"))
	ti.TextStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#87ceeb"))
	return ti
}

func newSearchInput() textinput.Model {
	ti := textinput.New()
	ti.Prompt = "search: "
	ti.PromptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#ffa07a"))
	ti.TextStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#ffa07a"))
	return ti
}

func fuzzyFilter(items []rotor.Item, term string) []rotor.Item {
	if term == "" {
		return items
	}

	targets := make([]string, len(items))
	for i, item := range items {
		targets[i] = item.String()
	}

	matches := fuzzy.Find(term, targets)
	if len(matches) == 0 {
		return nil
	}

	result := make([]rotor.Item, len(matches))
	for i, match := range matches {
		result[i] = items[match.Index]
	}
	return result
}

func fuzzySearch(items []rotor.Item, term string) int {
	if term == "" || len(items) == 0 {
		return -1
	}

	targets := make([]string, len(items))
	for i, item := range items {
		targets[i] = item.String()
	}

	matches := fuzzy.Find(term, targets)
	if len(matches) == 0 {
		return -1
	}

	return matches[0].Index
}

func (m *model) applyFilter() {
	idx := m.selectedRotor
	term := m.filterInputs[idx].Value()
	original := m.originalItems[idx]

	filtered := fuzzyFilter(original, term)
	if filtered == nil {
		m.rotors[idx].SetItems([]rotor.Item{})
	} else {
		m.rotors[idx].SetItems(filtered)
	}
}

func (m *model) applySearch() {
	idx := m.selectedRotor
	term := m.searchInputs[idx].Value()
	original := m.originalItems[idx]

	matchIdx := fuzzySearch(original, term)
	m.notFound = (term != "" && matchIdx == -1)

	if matchIdx >= 0 {
		m.rotors[idx].Select(matchIdx)
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.mode != modeNormal {
		return m.handleInputMode(msg)
	}
	return m.handleNormalMode(msg)
}

func (m model) handleInputMode(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			m.mode = modeNormal
			return m, nil

		case "ctrl+u":
			if m.mode == modeFilter {
				m.filterInputs[m.selectedRotor].SetValue("")
				m.applyFilter()
			} else {
				m.searchInputs[m.selectedRotor].SetValue("")
				m.notFound = false
			}
			return m, nil
		}
	}

	var ti *textinput.Model
	if m.mode == modeFilter {
		ti = m.filterInputs[m.selectedRotor]
	} else {
		ti = m.searchInputs[m.selectedRotor]
	}

	*ti, _ = ti.Update(msg)

	if m.mode == modeFilter {
		m.applyFilter()
	} else {
		m.applySearch()
	}

	return m, nil
}

func (m model) handleNormalMode(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "left", "h":
			if m.selectedRotor > 0 {
				m.selectedRotor--
			} else {
				m.selectedRotor = len(m.rotors) - 1
			}

		case "right", "l":
			if m.selectedRotor < len(m.rotors)-1 {
				m.selectedRotor++
			} else {
				m.selectedRotor = 0
			}

		case "up", "k":
			m.rotors[m.selectedRotor].Down()

		case "down", "j":
			m.rotors[m.selectedRotor].Up()

		case " ":
			item := m.rotors[m.selectedRotor].SelectedItem()
			if item != nil {
				m.output += item.String()
			}

		case "backspace":
			if len(m.output) > 0 {
				m.output = m.output[:len(m.output)-1]
			}

		case "f":
			m.mode = modeFilter
			m.filterInputs[m.selectedRotor].Focus()
			return m, nil

		case "/":
			m.mode = modeSearch
			m.searchInputs[m.selectedRotor].Focus()
			return m, nil
		}
	}

	return m, nil
}

func (m model) View() string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("205")).
		Bold(true).
		MarginBottom(1)

	b.WriteString(titleStyle.Render("🎰 Slot Machine Rotors"))
	b.WriteString("\n\n")

	labels := []string{"Letters", "Numbers", "Symbols", "Black Parade"}

	selectedStyle := lipgloss.NewStyle().
		Border(lipgloss.DoubleBorder()).
		BorderForeground(lipgloss.Color("205")).
		Padding(1, 2).
		Margin(1)

	normalStyle := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		Padding(1, 2).
		Margin(1)

	notFoundStyle := normalStyle.
		BorderForeground(lipgloss.Color("#ff4444"))

	rotorBoxes := make([]string, 4)

	for i := range 4 {
		style := normalStyle
		if i == m.selectedRotor {
			style = selectedStyle
		}

		view := m.rotors[i].View()
		if len(m.rotors[i].Items()) == 0 && m.mode == modeFilter {
			view = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#666666")).
				Render("∅ no matches")
		}

		labelStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("86"))
		if m.mode == modeFilter && i == m.selectedRotor {
			filterTerm := m.filterInputs[i].Value()
			if filterTerm != "" {
				filtered := fuzzyFilter(m.originalItems[i], filterTerm)
				count := "0"
				if filtered != nil {
					count = fmt.Sprintf("%d", len(filtered))
				}
				total := len(m.originalItems[i])
				labelStyle = labelStyle.SetString(
					fmt.Sprintf("%s (%s/%d)", labels[i], count, total),
				)
			} else {
				labelStyle = labelStyle.SetString(labels[i])
			}
		} else {
			labelStyle = labelStyle.SetString(labels[i])
		}

		box := lipgloss.JoinVertical(lipgloss.Center,
			labelStyle.Render(),
			view,
		)

		if m.mode == modeSearch && i == m.selectedRotor && m.notFound {
			style = notFoundStyle
			box = lipgloss.JoinVertical(lipgloss.Center,
				labelStyle.Render(),
				view,
				lipgloss.NewStyle().Foreground(lipgloss.Color("#ff4444")).Render("NOTHING FOUND"),
			)
		}

		rotorBoxes[i] = style.Render(box)
	}

	row := lipgloss.JoinHorizontal(lipgloss.Top, rotorBoxes...)
	b.WriteString(row)

	if m.mode != modeNormal {
		b.WriteString("\n\n")
		inputBoxStyle := lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("62")).
			Padding(0, 1).
			MarginTop(1)

		if m.mode == modeFilter {
			b.WriteString(inputBoxStyle.Render(m.filterInputs[m.selectedRotor].View()))
		} else {
			b.WriteString(inputBoxStyle.Render(m.searchInputs[m.selectedRotor].View()))
		}
	}

	b.WriteString("\n\n")

	outputStyle := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("62")).
		Padding(0, 1).
		Width(40)

	outputLabel := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("Output:")
	b.WriteString(outputLabel + "\n")
	b.WriteString(outputStyle.Render(m.output))
	b.WriteString("\n\n")

	helpStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("241"))

	var help string
	switch m.mode {
	case modeNormal:
		help = "←/→: select  •  ↑/↓: spin  •  f: filter  •  /: search  •  space: add  •  q: quit"
	case modeFilter:
		help = "type to filter  •  esc: clear & exit  •  ctrl+u: clear"
	default:
		help = "type to search  •  esc: exit  •  ctrl+u: clear"
	}

	b.WriteString(helpStyle.Render(help))

	return b.String()
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}

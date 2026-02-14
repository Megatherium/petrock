// Package rotor provides a Bubble Tea component for a slot-machine style
// vertical list that cycles through items like a spinning drum.
package rotor

import (
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/charmbracelet/bubbles/key"
)

// Item represents an element in the rotor. Items must implement fmt.Stringer
// to provide their display representation.
type Item interface {
	fmt.Stringer
}

// StringItem is a simple string-based Item implementation.
type StringItem string

// String returns the underlying string value.
func (s StringItem) String() string { return string(s) }

// KeyMap defines keybindings for rotor navigation.
type KeyMap struct {
	Up   key.Binding
	Down key.Binding
}

// DefaultKeyMap returns a default keybinding configuration.
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Up: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "up"),
		),
		Down: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "down"),
		),
	}
}

// Styles holds styling options for the rotor.
type Styles struct {
	Selected lipgloss.Style
}

// DefaultStyles returns default styling options.
func DefaultStyles() Styles {
	return Styles{
		Selected: lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#EE6FF8", Dark: "#EE6FF8"}).
			Bold(true),
	}
}

// Model is the Bubble Tea model for the rotor component.
type Model struct {
	items             []Item
	index             int
	visible           int
	width             int
	KeyMap            KeyMap
	Styles            Styles
	foregroundColor   lipgloss.TerminalColor
	backgroundColor   lipgloss.TerminalColor
	selectedFgColor   lipgloss.TerminalColor
	selectedBgColor   lipgloss.TerminalColor
	ForegroundShading bool
	BackgroundShading bool
	ShadeIntensity    float64
}

// New creates a new rotor model with the given items and visible row count.
// Visible rows will always be odd (centered selection). Minimum is 3.
func New(items []Item, visibleRows int) Model {
	if visibleRows < 1 {
		visibleRows = 3
	}
	if visibleRows%2 == 0 {
		visibleRows++
	}
	return Model{
		items:           items,
		visible:         visibleRows,
		KeyMap:          DefaultKeyMap(),
		Styles:          DefaultStyles(),
		foregroundColor: lipgloss.AdaptiveColor{Light: "#1a1a1a", Dark: "#dddddd"},
		ShadeIntensity:  0.15,
	}
}

// SetItems replaces the rotor's item set.
func (m *Model) SetItems(items []Item) {
	m.items = items
	if m.index >= len(m.items) {
		m.index = 0
	}
}

// SetVisibleRows sets the number of visible rows (will be made odd).
func (m *Model) SetVisibleRows(n int) {
	if n < 1 {
		n = 3
	}
	if n%2 == 0 {
		n++
	}
	m.visible = n
}

// SetWidth sets the rendering width.
func (m *Model) SetWidth(width int) {
	m.width = width
}

// SetForegroundColor sets the foreground color for non-selected items.
func (m *Model) SetForegroundColor(c lipgloss.TerminalColor) {
	m.foregroundColor = c
}

// SetBackgroundColor sets the background color for all items.
func (m *Model) SetBackgroundColor(c lipgloss.TerminalColor) {
	m.backgroundColor = c
}

// SetSelectedForegroundColor sets the foreground color for the selected item.
func (m *Model) SetSelectedForegroundColor(c lipgloss.TerminalColor) {
	m.selectedFgColor = c
}

// SetSelectedBackgroundColor sets the background color for the selected item.
func (m *Model) SetSelectedBackgroundColor(c lipgloss.TerminalColor) {
	m.selectedBgColor = c
}

// Index returns the current selection index.
func (m Model) Index() int {
	return m.index
}

// SelectedItem returns the currently selected item, or nil if empty.
func (m Model) SelectedItem() Item {
	if len(m.items) == 0 {
		return nil
	}
	return m.items[m.index]
}

// Items returns all items in the rotor.
func (m Model) Items() []Item {
	return m.items
}

// Select sets the selection index (wraps around).
func (m *Model) Select(index int) {
	if len(m.items) == 0 {
		return
	}
	m.index = ((index % len(m.items)) + len(m.items)) % len(m.items)
}

// Up moves selection up (cyclic).
func (m *Model) Up() {
	if len(m.items) == 0 {
		return
	}
	m.index++
	if m.index >= len(m.items) {
		m.index = 0
	}
}

// Down moves selection down (cyclic).
func (m *Model) Down() {
	if len(m.items) == 0 {
		return
	}
	m.index--
	if m.index < 0 {
		m.index = len(m.items) - 1
	}
}

// Init satisfies tea.Model.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles key messages for navigation.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.KeyMap.Up):
			m.Up()
		case key.Matches(msg, m.KeyMap.Down):
			m.Down()
		}
	}
	return m, nil
}

func shadeColor(c lipgloss.TerminalColor, factor float64) lipgloss.TerminalColor {
	hex := toHex(c)
	if hex == "" {
		return c
	}
	r, g, b := hexToRGB(hex)
	darkR := uint8(float64(r) * (1 - factor))
	darkG := uint8(float64(g) * (1 - factor))
	darkB := uint8(float64(b) * (1 - factor))
	return lipgloss.Color(rgbToHex(darkR, darkG, darkB))
}

func toHex(c lipgloss.TerminalColor) string {
	switch v := c.(type) {
	case lipgloss.Color:
		s := string(v)
		if strings.HasPrefix(s, "#") {
			return s
		}
		return ""
	case lipgloss.AdaptiveColor:
		return v.Dark
	default:
		return ""
	}
}

func hexToRGB(hex string) (uint8, uint8, uint8) {
	if len(hex) == 7 {
		r, _ := strconv.ParseUint(hex[1:3], 16, 8)
		g, _ := strconv.ParseUint(hex[3:5], 16, 8)
		b, _ := strconv.ParseUint(hex[5:7], 16, 8)
		return uint8(r), uint8(g), uint8(b)
	}
	return 128, 128, 128
}

func rgbToHex(r, g, b uint8) string {
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

func (m Model) styleSelected(text string) string {
	style := lipgloss.NewStyle().Bold(true)

	if m.selectedFgColor != nil {
		style = style.Foreground(m.selectedFgColor)
	} else {
		style = style.Foreground(m.Styles.Selected.GetForeground())
	}

	if m.selectedBgColor != nil {
		style = style.Background(m.selectedBgColor)
	} else if m.backgroundColor != nil {
		style = style.Background(m.backgroundColor)
	}

	return style.Render(text)
}

func (m Model) styleNormal(text string, shadeFactor float64) string {
	style := lipgloss.NewStyle()

	if m.ForegroundShading && m.foregroundColor != nil {
		style = style.Foreground(shadeColor(m.foregroundColor, shadeFactor))
	} else if m.foregroundColor != nil {
		style = style.Foreground(m.foregroundColor)
	}

	if m.BackgroundShading && m.backgroundColor != nil {
		style = style.Background(shadeColor(m.backgroundColor, shadeFactor))
	} else if m.backgroundColor != nil {
		style = style.Background(m.backgroundColor)
	}

	return style.Render(text)
}

// View renders the rotor as a vertical list with selection centered.
func (m Model) View() string {
	if len(m.items) == 0 {
		return ""
	}

	halfVisible := m.visible / 2
	lines := make([]string, 0, m.visible)

	for i := -halfVisible; i <= halfVisible; i++ {
		itemIndex := ((m.index+i)%len(m.items) + len(m.items)) % len(m.items)
		item := m.items[itemIndex]
		text := item.String()

		if i == 0 {
			text = m.styleSelected(text)
		} else {
			distanceFromCenter := abs(i)
			shadeFactor := float64(distanceFromCenter) * m.ShadeIntensity
			text = m.styleNormal(text, shadeFactor)
		}

		lines = append(lines, text)
	}

	result := strings.Join(lines, "\n")
	if m.width > 0 {
		result = lipgloss.NewStyle().Width(m.width).Render(result)
	}
	return result
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

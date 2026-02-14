package rotor

import (
	"strings"
	"testing"
)

func TestRotorNavigation(t *testing.T) {
	items := []Item{
		StringItem("A"),
		StringItem("B"),
		StringItem("C"),
	}
	m := New(items, 3)

	if m.Index() != 0 {
		t.Errorf("expected initial index 0, got %d", m.Index())
	}

	m.Down()
	if m.Index() != 2 {
		t.Errorf("expected index 2 after down, got %d", m.Index())
	}

	m.Down()
	if m.Index() != 1 {
		t.Errorf("expected index 1 after second down, got %d", m.Index())
	}

	m.Down()
	if m.Index() != 0 {
		t.Errorf("expected index 0 after wrap-around, got %d", m.Index())
	}

	m.Up()
	if m.Index() != 1 {
		t.Errorf("expected index 1 after up from 0, got %d", m.Index())
	}
}

func TestRotorSelect(t *testing.T) {
	items := []Item{
		StringItem("A"),
		StringItem("B"),
		StringItem("C"),
	}
	m := New(items, 3)

	m.Select(5)
	if m.Index() != 2 {
		t.Errorf("expected index 2 after Select(5), got %d", m.Index())
	}

	m.Select(-1)
	if m.Index() != 2 {
		t.Errorf("expected index 2 after Select(-1), got %d", m.Index())
	}
}

func TestRotorView(t *testing.T) {
	items := []Item{
		StringItem("A"),
		StringItem("B"),
		StringItem("C"),
		StringItem("D"),
		StringItem("E"),
	}
	m := New(items, 3)

	view := m.View()
	lines := strings.Split(view, "\n")
	if len(lines) != 3 {
		t.Errorf("expected 3 lines, got %d", len(lines))
	}

	if !strings.Contains(lines[0], "E") {
		t.Errorf("expected first line to contain 'E' (item before A), got %s", lines[0])
	}
	if !strings.Contains(lines[1], "A") {
		t.Errorf("expected second (center) line to contain 'A', got %s", lines[1])
	}
	if !strings.Contains(lines[2], "B") {
		t.Errorf("expected third line to contain 'B', got %s", lines[2])
	}

	m.Down()
	view = m.View()
	lines = strings.Split(view, "\n")

	if !strings.Contains(lines[0], "D") {
		t.Errorf("expected first line to contain 'D', got %s", lines[0])
	}
	if !strings.Contains(lines[1], "E") {
		t.Errorf("expected second (center) line to contain 'E', got %s", lines[1])
	}
	if !strings.Contains(lines[2], "A") {
		t.Errorf("expected third line to contain 'A', got %s", lines[2])
	}
}

func TestEmptyRotor(t *testing.T) {
	m := New([]Item{}, 3)

	if m.SelectedItem() != nil {
		t.Errorf("expected nil item for empty rotor")
	}

	m.Down()
	if m.Index() != 0 {
		t.Errorf("expected index 0 for empty rotor, got %d", m.Index())
	}

	if m.View() != "" {
		t.Errorf("expected empty view for empty rotor, got %s", m.View())
	}
}

func TestVisibleRowsAlwaysOdd(t *testing.T) {
	m := New([]Item{}, 2)
	if m.visible%2 == 0 {
		t.Errorf("expected odd visible rows, got %d", m.visible)
	}

	m.SetVisibleRows(4)
	if m.visible%2 == 0 {
		t.Errorf("expected odd visible rows after SetVisibleRows, got %d", m.visible)
	}
}

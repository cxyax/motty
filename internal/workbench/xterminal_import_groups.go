package workbench

import (
	"errors"
	"fmt"
	"maps"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/ui"
	"openterm/internal/sessionimport"
)

// An SSH text export names folders by ID. Keep only the references for the
// hosts in this preview, not the clipboard text or a path to a user's repository.
type xterminalGroupLookup struct {
	refs   map[uint32]string
	loaded bool
}

// xterminalUnfiledGroups matches the import's full SSH identity, not just an
// address. A match must be unique in the catalog, unfiled, and unanimous in the
// source. A folder import has paths already; a text import has IDs to resolve.
func (state *State) xterminalUnfiledGroups(entries []sessionimport.Entry, newHosts []Host, client sessionimport.Client) map[uint32]string {
	targets := make(map[sessionImportHostKey]uint32)
	for _, hosts := range [][]Host{state.hosts, newHosts} {
		for _, host := range hosts {
			if !host.isSSH() {
				continue
			}
			key := sessionImportHostKeyFor(host)
			if _, seen := targets[key]; seen || host.Group != "" {
				targets[key] = 0
			} else {
				targets[key] = host.ID
			}
		}
	}
	groups := make(map[uint32]string)
	for _, entry := range entries {
		if entry.Protocol != sessionimport.SSH {
			continue
		}
		id := targets[sessionImportHostKeyFor(Host{Label: entry.Name, Address: entry.Host, User: entry.User, Port: uint16(entry.Port)})]
		if id == 0 {
			continue
		}
		group := entry.XterminalGroupID
		if client == sessionimport.Xterminal {
			group = normalizeHostGroupPath(entry.Group)
		}
		if previous, seen := groups[id]; seen && previous != group {
			group = ""
		}
		groups[id] = group
	}
	maps.DeleteFunc(groups, func(_ uint32, group string) bool { return group == "" })
	return groups
}

func (state *State) chooseXterminalGroupFolder() {
	pending, m := &state.sessionImport, state.messages.Tools
	if len(pending.xterminalGroups.refs) == 0 {
		return
	}
	title := fmt.Sprintf(m.ImportConfigFolderPickerFmt, "Xterminal")
	folder, err := state.options.OpenDirectory(app.OpenDirectoryOptions{Title: title, ShowHiddenFiles: true})
	if errors.Is(err, app.ErrCanceled) || err == nil && folder == "" {
		return
	}
	if err != nil {
		state.showActionFailure(title, err, state.messages.ActionFeedback.FilePickerFailed)
		return
	}
	paths, err := sessionimport.XterminalGroupPaths(folder)
	if err != nil {
		state.showFileReadFailure(title, err, fmt.Sprintf(state.messages.ActionFeedback.ImportFolderFailedFmt, "Xterminal"))
		return
	}
	fills := make(map[uint32]string)
	for hostID, ref := range pending.xterminalGroups.refs {
		if path := normalizeHostGroupPath(paths[ref]); path != "" {
			fills[hostID] = path
		}
	}
	// Replace only a successful lookup. Cancel and read errors keep the old
	// preview. Neither hosts nor secrets change until the normal commit.
	pending.plan.groupFills = fills
	pending.xterminalGroups.loaded = true
}

func (state *State) declareXterminalGroupChoice(c ui.C) {
	pending, m := &state.sessionImport, state.messages.Tools
	if len(pending.xterminalGroups.refs) == 0 {
		return
	}
	hint := m.ImportXterminalGroupsHint
	if pending.xterminalGroups.loaded {
		hint = fmt.Sprintf(m.ImportXterminalGroupsMatchedFmt, len(pending.plan.groupFills), len(pending.xterminalGroups.refs))
	}
	ui.Row(c).FillWidth().Gap(12).Items(ui.Center).Children(func() {
		ui.Paragraph(c, hint, 0).Grow(1).Basis(0).FontSize(metrics.FontSizeS).LineHeight(18).Color(state.pal.muted)
		if ui.Button(c, m.ImportXterminalGroupsChoose).Small().Outline().Shrink(0).Clicked() {
			c.After(state.chooseXterminalGroupFolder)
		}
	})
}

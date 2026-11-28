package main

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func (m *phraseManager) refreshSkills(force bool) {
	skills, err := m.vault.listSkills(force)
	if m.result(err) {
		m.skillEntries = skills
	}
	if !slices.ContainsFunc(m.skillEntries, func(s Skill) bool { return s.Name == m.skill }) {
		m.skill, m.skillText = "", ""
	}
}

func (m *phraseManager) loadSkill(name string) {
	content, err := m.vault.skillContent(name)
	if m.result(err) {
		m.skill, m.skillText, m.skillPath = name, content["content"], content["filePath"]
		m.notice = ""
		m.skillEditor = editor.State{Buffer: editor.NewBuffer(m.skillText), SoftWrap: true, ReadOnly: true,
			NoScrollPastEnd: true, LineNumbers: editor.LineNumbersOff, Font: ui.Font{Family: "monospace", Size: 11.5}}
		m.skillEditor.Buffer.SetLanguage(editor.LanguageForText("SKILL.md", ""))
	}
}

func (m *phraseManager) enableSkill(name string, enabled bool) {
	names := slices.Clone(configStrings(m.vault.config["enabledSkills"]))
	names = slices.DeleteFunc(names, func(n string) bool { return n == name })
	if enabled {
		names = append(names, name)
	}
	m.vault.config["enabledSkills"] = names
	if m.result(m.vault.saveConfig()) {
		m.refreshSkills(false)
	}
}

func (m *phraseManager) chooseSkillDirectory() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: m.window, Title: "Select Skills Directory", Directory: true})
		m.window.Update(func() {
			if m.result(err) && len(paths) > 0 {
				m.setSkillDirectory(paths[0])
			}
		})
	}()
}

func (m *phraseManager) setSkillDirectory(path string) {
	m.vault.config["skillDir"] = path
	if m.result(m.vault.saveConfig()) {
		m.skill, m.skillText, m.skillEntries = "", "", nil
		m.refreshSkills(true)
	}
}

func (m *phraseManager) skillsView(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Children(func() {
		ui.Row(c).FillWidth().MaxWidth(744).Padding(16, 22, 4).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "External Skills").FontWeight(600).FontSize(20).Grow(1)
			managerAction(c, "Choose directory…", t.TextMuted, m.chooseSkillDirectory)
			managerAction(c, "Refresh", t.TextMuted, func() {
				m.refreshSkills(true)
				if m.skill != "" {
					m.loadSkill(m.skill)
				}
			})
			if m.vault.text("skillDir") != "" {
				managerAction(c, "Clear", t.TextMuted, func() { m.setSkillDirectory("") })
			}
		})
		if m.vault.text("skillDir") == "" {
			ui.Column(c).Center().Grow(1).Gap(8).Children(func() {
				ui.Text(c, "Choose a directory to find SKILL.md files").Bold()
				smallText(c, "Enabled Skills appear when you type / in the quick panel.")
			})
			return
		}
		ui.Row(c).Grow(1).FillWidth().AlignItems(ui.Stretch).Children(func() {
			ui.Column(c).Width(246).Shrink(0).BorderWidth(0, 1, 0, 0).BorderColor(t.Border).Children(func() {
				ui.Column(c).Padding(0, 12, 6).Gap(6).Children(func() {
					managerSearch(c, &m.filter, "Search Skills", "Search Skills")
				})
				ui.Scroll(c).Grow(1).MinHeight(0).FillWidth().Children(func() {
					ui.Column(c).FillWidth().Padding(0, 10).Gap(3).Children(func() {
						query := searchKey(strings.TrimSpace(m.filter))
						for _, skill := range m.skillEntries {
							if (m.enabledOnly && !skill.Enabled) || !strings.Contains(searchKey(skill.Trigger+" "+skill.Description), query) {
								continue
							}
							row := ui.Row(c).AlignItems(ui.Center).Gap(6).Radius(6).Padding(3, 6)
							if m.skill == skill.Name {
								row.Background(t.SurfacePressed)
							} else if row.Hovered() {
								row.Background(t.SurfaceHover)
							}
							row.Children(func() {
								on := skill.Enabled
								if ui.Checkbox(c, &on, "").Label("Enable " + skill.Trigger).Changed() {
									m.enableSkill(skill.Name, on)
								}
								button := ui.ButtonBase(c).Label(skill.Trigger).Tooltip(skill.Description).Grow(1).MinWidth(0)
								button.Children(func() {
									ui.Column(c).Gap(2).FillWidth().Children(func() {
										ui.Text(c, skill.Trigger).FontWeight(600).FontSize(12).SingleLine()
										if skill.Description != "" {
											smallText(c, skill.Description).FontSize(11).SingleLine()
										}
									})
								})
								if button.Clicked() {
									m.loadSkill(skill.Name)
								}
							})
						}
					})
				})
				ui.Row(c).Padding(7, 12).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Checkbox(c, &m.enabledOnly, "Enabled only").FontSize(11.5)
					path := m.vault.text("skillDir")
					smallText(c, filepath.Base(path)).Tooltip(path).FontSize(10.5).Grow(1).TextAlign(ui.End).SingleLine()
				})
			})
			if m.skill == "" {
				ui.Column(c).Grow(1).Center().Children(func() {
					smallText(c, "Select a Skill to see its source.")
				})
				return
			}
			ui.Column(c).Grow(1).MinWidth(0).Padding(0, 12, 0, 18).Children(func() {
				ui.Row(c).Padding(0, 0, 2).Gap(9).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "/"+m.skill).FontWeight(600).FontSize(15).SingleLine()
					managerAction(c, "Copy all", t.TextMuted, func() {
						if m.result(writeClipboard(m.skillText, "")) {
							m.notice = "Copied"
						}
					})
					smallText(c, m.notice)
				})
				path := m.skillPath
				if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(path, home+"/") {
					path = "~" + path[len(home):]
				}
				smallText(c, path).Font("Menlo").FontSize(10.5).Padding(0, 0, 5).Tooltip(m.skillPath).SingleLine()
				managerCode(c, &m.skillEditor, "Skill source")
			})
		})
	})
}

func (m *phraseManager) usageView(c *ui.Context) {
	t := c.Theme()
	rows := slices.Clone(m.data.Phrases)
	slices.SortStableFunc(rows, func(a, b Phrase) int {
		if order := cmp.Compare(b.UsageCount, a.UsageCount); order != 0 {
			return order
		}
		return cmp.Compare(searchKey(a.Phrase), searchKey(b.Phrase))
	})
	total, used := 0, 0
	for _, row := range rows {
		total += row.UsageCount
		if row.UsageCount > 0 {
			used++
		}
	}
	ui.Scroll(c).Grow(1).FillWidth().MinHeight(0).Children(func() {
		ui.Column(c).Padding(20, 22).Gap(10).FillWidth().MaxWidth(744).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Usage").FontWeight(600).FontSize(20).Grow(1)
				managerAction(c, "Refresh", t.TextMuted, m.reload)
			})
			smallText(c, fmt.Sprintf("Times used %d  ·  Phrases used %d / %d", total, used, len(rows))).FontSize(11.5)
			managerSection(c, "MOST USED").Padding(6, 0, 0)
			if used == 0 {
				smallText(c, "Copy or insert a phrase to start tracking usage.")
			} else {
				ui.Column(c).Gap(7).FillWidth().Children(func() {
					for _, p := range rows[:min(7, used)] {
						ui.Row(c).Gap(12).Height(15).AlignItems(ui.Center).Children(func() {
							ui.Text(c, p.Phrase).FontSize(11.5).SingleLine().Width(180)
							ui.Box(c).Grow(1).Height(6).Background(managerWell(t)).Radius(3).Children(func() {
								ui.Box(c).WidthPercent(float32(p.UsageCount) * 100 / float32(rows[0].UsageCount)).
									Height(6).Background(t.Accent.Alpha(.84)).Radius(3)
							})
							managerMetric(c, p.UsageCount).FontSize(11).Width(40)
						})
					}
				})
			}
			managerSection(c, "ALL PHRASES").Padding(6, 0, 0)
			if len(rows) == 0 {
				smallText(c, "No phrases")
			}
			ui.Column(c).Gap(1).FillWidth().Children(func() {
				for i, p := range rows {
					ui.Row(c).Gap(10).Height(27).Padding(0, 8).AlignItems(ui.Center).Children(func() {
						managerMetric(c, i+1).FontSize(10.5).Width(30).TextAlign(ui.Start)
						ui.Text(c, p.Phrase).FontSize(12).SingleLine().Grow(1)
						managerMetric(c, p.UsageCount).FontSize(11).Width(44)
					})
				}
			})
		})
	})
}

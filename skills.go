package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Skill struct {
	Name        string `json:"name" yaml:"name"`
	Description string `json:"description" yaml:"description"`
	Trigger     string `json:"trigger" yaml:"-"`
	FilePath    string `json:"filePath" yaml:"-"`
	Mismatch    bool   `json:"mismatch" yaml:"-"`
	Enabled     bool   `json:"enabled" yaml:"-"`
}

type skillIndex struct {
	root    string
	updated time.Time
	entries []Skill
}

func (v *Vault) listSkills(refresh bool) ([]Skill, error) {
	root := v.text("skillDir")
	if refresh || v.skills.root != root || time.Since(v.skills.updated) >= 2*time.Second {
		entries := []Skill{}
		if root != "" {
			resolved, err := filepath.EvalSymlinks(root)
			if err != nil {
				return nil, err
			}
			err = filepath.WalkDir(resolved, func(path string, entry fs.DirEntry, err error) error {
				if err != nil {
					return nil // A removed/unreadable file is not a usable Skill.
				}
				if entry.IsDir() && (entry.Name() == ".git" || entry.Name() == "node_modules") {
					return filepath.SkipDir
				}
				if entry.IsDir() || entry.Name() != "SKILL.md" {
					return nil
				}
				content, err := os.ReadFile(path)
				if err != nil {
					return nil
				}
				normalized := strings.ReplaceAll(string(content), "\r\n", "\n")
				parts := strings.SplitN(normalized, "---", 3)
				if len(parts) != 3 || parts[0] != "" {
					return nil
				}
				var skill Skill
				if yaml.Unmarshal([]byte(parts[1]), &skill) != nil || skill.Name == "" {
					return nil
				}
				skill.Name = strings.TrimSpace(skill.Name)
				skill.Description = strings.TrimSpace(skill.Description)
				skill.Trigger, skill.FilePath = "/"+skill.Name, path
				skill.Mismatch = filepath.Base(filepath.Dir(path)) != skill.Name
				entries = append(entries, skill)
				return nil
			})
			if err != nil {
				return nil, err
			}
		}
		slices.SortFunc(entries, func(a, b Skill) int { return strings.Compare(a.Name, b.Name) })
		v.skills = skillIndex{root: root, updated: time.Now(), entries: entries}
	}
	entries := slices.Clone(v.skills.entries)
	enabled := configStrings(v.config["enabledSkills"])
	for i := range entries {
		entries[i].Enabled = contains(enabled, entries[i].Name)
	}
	return entries, nil
}

func (v *Vault) skillContent(name string) (map[string]string, error) {
	entries, err := v.listSkills(false)
	if err != nil {
		return nil, err
	}
	for _, skill := range entries {
		if skill.Name == name {
			content, err := os.ReadFile(skill.FilePath)
			return map[string]string{"content": string(content), "filePath": skill.FilePath}, err
		}
	}
	return nil, fmt.Errorf("Skill not available: %s", name)
}

func (v *Vault) search(query string) ([]Phrase, error) {
	rows, err := v.store.phrases("WHERE status!='archived'")
	if err != nil || !strings.HasPrefix(query, "/") || v.text("skillDir") == "" {
		return rows, err
	}
	skills, err := v.listSkills(false)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return rows, nil
	}
	needle := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(query, "/")))
	for _, skill := range skills {
		if skill.Enabled && (needle == "" || strings.Contains(strings.ToLower(skill.Trigger+" "+skill.Description), needle)) {
			rows = append(rows, Phrase{
				ID: "skill:" + skill.Name, Phrase: skill.Trigger, ExpandedText: skill.Description,
				Type: "plain", IsSkill: true, SkillName: skill.Name,
				FilePath: skill.FilePath, Mismatch: skill.Mismatch,
			})
		}
	}
	return rows, nil
}

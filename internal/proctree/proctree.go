package proctree

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type Process struct {
	PID      int
	PPID     int
	Name     string
	Children []*Process
}

func Load(rootPID int) (*Process, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, fmt.Errorf("read /proc: %w", err)
	}
	processes := make(map[int]*Process)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		process, err := readProcess(pid)
		if err != nil {
			continue
		}
		processes[pid] = process
	}
	for _, process := range processes {
		parent, ok := processes[process.PPID]
		if !ok || parent == process {
			continue
		}
		parent.Children = append(parent.Children, process)
	}
	for _, process := range processes {
		sort.Slice(process.Children, func(i, j int) bool {
			return process.Children[i].PID < process.Children[j].PID
		})
	}
	root, ok := processes[rootPID]
	if !ok {
		return nil, fmt.Errorf("pid %d not found", rootPID)
	}
	return root, nil
}

func readProcess(pid int) (*Process, error) {
	path := filepath.Join("/proc", strconv.Itoa(pid), "status")
	return readProcessFile(path, pid)
}

func readProcessFile(path string, pid int) (*Process, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	process := &Process{PID: pid}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case strings.HasPrefix(line, "Name:"):
			process.Name = strings.TrimSpace(strings.TrimPrefix(line, "Name:"))
		case strings.HasPrefix(line, "PPid:"):
			value := strings.TrimSpace(strings.TrimPrefix(line, "PPid:"))
			ppid, err := strconv.Atoi(value)
			if err != nil {
				return nil, fmt.Errorf("parse ppid for %d: %w", pid, err)
			}
			process.PPID = ppid
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if process.Name == "" {
		process.Name = "unknown"
	}
	return process, nil
}

func Filter(root *Process, name string, maxDepth int) *Process {
	if root == nil {
		return nil
	}
	needle := strings.ToLower(strings.TrimSpace(name))
	var walk func(*Process, int) *Process
	walk = func(process *Process, level int) *Process {
		if maxDepth > 0 && level > maxDepth {
			return nil
		}
		clone := &Process{PID: process.PID, PPID: process.PPID, Name: process.Name}
		for _, child := range process.Children {
			if kept := walk(child, level+1); kept != nil {
				clone.Children = append(clone.Children, kept)
			}
		}
		matches := needle == "" || strings.Contains(strings.ToLower(process.Name), needle)
		if matches || len(clone.Children) > 0 {
			return clone
		}
		return nil
	}
	return walk(root, 0)
}

func Render(root *Process) string {
	if root == nil {
		return ""
	}
	var builder strings.Builder
	fmt.Fprintf(&builder, "%s (%d)\n", root.Name, root.PID)
	writeChildren(&builder, root.Children, "")
	return builder.String()
}

func writeChildren(builder *strings.Builder, children []*Process, prefix string) {
	for index, child := range children {
		last := index == len(children)-1
		branch := "├─ "
		next := "│  "
		if last {
			branch = "└─ "
			next = "   "
		}
		fmt.Fprintf(builder, "%s%s%s (%d)\n", prefix, branch, child.Name, child.PID)
		writeChildren(builder, child.Children, prefix+next)
	}
}

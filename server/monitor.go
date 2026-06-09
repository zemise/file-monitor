package server

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type LogEntry struct {
	Time    string `json:"time"`
	Message string `json:"message"`
	Type    string `json:"type"` // "info", "success", "error"
}

type fileState struct {
	modTime time.Time
	size    int64
}

type Monitor struct {
	mu            sync.Mutex
	running       bool
	stopCh        chan struct{}
	sourcePaths   []string
	destDir       string
	fileStates    map[string]fileState // path -> baseline modTime + size
	lastCheckTime time.Time
	lastCopyTime  time.Time
	logs          []LogEntry
	checkInterval time.Duration
}

func NewMonitor() *Monitor {
	return &Monitor{
		checkInterval: 2 * time.Second,
		logs:          make([]LogEntry, 0),
		fileStates:    make(map[string]fileState),
	}
}

func (m *Monitor) SetPaths(sourcePaths []string, destDir string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sourcePaths = sourcePaths
	m.destDir = destDir
}

func (m *Monitor) GetConfig() ([]string, string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := make([]string, len(m.sourcePaths))
	copy(cp, m.sourcePaths)
	return cp, m.destDir
}

func (m *Monitor) GetStatus() map[string]interface{} {
	m.mu.Lock()
	defer m.mu.Unlock()
	status := map[string]interface{}{
		"running":       m.running,
		"fileCount":     len(m.sourcePaths),
		"lastCheckTime": nil,
		"lastCopyTime":  nil,
	}
	if !m.lastCheckTime.IsZero() {
		status["lastCheckTime"] = m.lastCheckTime.Format("15:04:05")
	}
	if !m.lastCopyTime.IsZero() {
		status["lastCopyTime"] = m.lastCopyTime.Format("15:04:05")
	}
	return status
}

func (m *Monitor) GetLogs() []LogEntry {
	m.mu.Lock()
	defer m.mu.Unlock()
	result := make([]LogEntry, len(m.logs))
	copy(result, m.logs)
	return result
}

func (m *Monitor) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.running {
		return fmt.Errorf("监控已在运行中")
	}
	if len(m.sourcePaths) == 0 || m.destDir == "" {
		return fmt.Errorf("请先设置至少一个源文件路径和目标文件夹路径")
	}
	if info, err := os.Stat(m.destDir); err != nil || !info.IsDir() {
		return fmt.Errorf("目标文件夹不存在: %s", m.destDir)
	}

	// Validate all source files and record baselines
	m.fileStates = make(map[string]fileState)
	for _, p := range m.sourcePaths {
		info, err := os.Stat(p)
		if err != nil {
			return fmt.Errorf("源文件不存在: %s", p)
		}
		m.fileStates[p] = fileState{modTime: info.ModTime(), size: info.Size()}
	}

	m.running = true
	m.stopCh = make(chan struct{})
	go m.loop()

	m.addLog(fmt.Sprintf("监控已启动，共 %d 个文件", len(m.sourcePaths)), "info")
	return nil
}

func (m *Monitor) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.running {
		return
	}
	close(m.stopCh)
	m.running = false
	m.addLog("监控已停止", "info")
}

func (m *Monitor) addLog(message, logType string) {
	m.logs = append(m.logs, LogEntry{
		Time:    time.Now().Format("15:04:05"),
		Message: message,
		Type:    logType,
	})
	if len(m.logs) > 200 {
		m.logs = m.logs[len(m.logs)-200:]
	}
}

func (m *Monitor) loop() {
	ticker := time.NewTicker(m.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-m.stopCh:
			return
		case <-ticker.C:
			m.checkAndCopy()
		}
	}
}

func (m *Monitor) checkAndCopy() {
	m.mu.Lock()
	paths := make([]string, len(m.sourcePaths))
	copy(paths, m.sourcePaths)
	destDir := m.destDir
	states := make(map[string]fileState, len(m.fileStates))
	for k, v := range m.fileStates {
		states[k] = v
	}
	m.lastCheckTime = time.Now()
	m.mu.Unlock()

	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			m.addLog(fmt.Sprintf("检查文件失败 [%s]: %v", filepath.Base(p), err), "error")
			continue
		}

		prev, known := states[p]
		if !known {
			// New file added during monitoring, record baseline
			m.mu.Lock()
			m.fileStates[p] = fileState{modTime: info.ModTime(), size: info.Size()}
			m.mu.Unlock()
			continue
		}

		if info.ModTime().Equal(prev.modTime) && info.Size() == prev.size {
			continue
		}

		m.addLog(fmt.Sprintf("检测到变动 [%s] (大小: %d → %d)",
			filepath.Base(p), prev.size, info.Size()), "info")

		destPath := filepath.Join(destDir, filepath.Base(p))
		if err := copyFile(p, destPath); err != nil {
			m.addLog(fmt.Sprintf("复制失败 [%s]: %v", filepath.Base(p), err), "error")
			continue
		}

		m.mu.Lock()
		m.fileStates[p] = fileState{modTime: info.ModTime(), size: info.Size()}
		m.lastCopyTime = time.Now()
		m.mu.Unlock()

		m.addLog(fmt.Sprintf("复制成功 [%s] → %s", filepath.Base(p), destPath), "success")
	}
}

func copyFile(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	if _, err := io.Copy(dstFile, srcFile); err != nil {
		return err
	}

	srcInfo, _ := os.Stat(src)
	return os.Chtimes(dst, srcInfo.ModTime(), srcInfo.ModTime())
}

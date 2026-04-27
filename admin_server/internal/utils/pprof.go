package utils

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"time"

	"github.com/quietking0312/component/mlog"

	"go.uber.org/zap"
)

// PprofConfig pprof 配置
type PprofConfig struct {
	// CPUProfile 是否启用 CPU 分析
	CPUProfile bool
	// MemProfile 是否启用内存分析
	MemProfile bool
	// GoroutineProfile 是否启用 Goroutine 分析
	GoroutineProfile bool
	// BlockProfile 是否启用阻塞分析
	BlockProfile bool
	// MutexProfile 是否启用互斥锁分析
	MutexProfile bool
	// ProfileDuration CPU 分析持续时间
	ProfileDuration time.Duration
	// OutputDir 分析文件输出目录
	OutputDir string
}

// DefaultPprofConfig 默认配置
var DefaultPprofConfig = PprofConfig{
	CPUProfile:       true,
	MemProfile:       true,
	GoroutineProfile: true,
	BlockProfile:     false,
	MutexProfile:     false,
	ProfileDuration:  30 * time.Second,
	OutputDir:        "./pprof",
}

// StartProfiling 启动性能分析
// 返回停止函数，调用后停止分析并保存结果
func StartProfiling(config PprofConfig) (stop func(), err error) {
	// 创建输出目录
	if err := os.MkdirAll(config.OutputDir, 0755); err != nil {
		return nil, fmt.Errorf("create pprof dir failed: %w", err)
	}

	// 生成时间戳
	timestamp := time.Now().Format("20060102_150405")
	var stopFuncs []func()

	// CPU 分析
	if config.CPUProfile {
		cpuFile := filepath.Join(config.OutputDir, fmt.Sprintf("cpu_%s.prof", timestamp))
		f, err := os.Create(cpuFile)
		if err != nil {
			return nil, fmt.Errorf("create cpu profile file failed: %w", err)
		}

		if err := pprof.StartCPUProfile(f); err != nil {
			f.Close()
			return nil, fmt.Errorf("start cpu profile failed: %w", err)
		}

		stopFuncs = append(stopFuncs, func() {
			pprof.StopCPUProfile()
			f.Close()
			mlog.Info("CPU profile saved", zap.String("file", cpuFile))
		})
	}

	// 内存分析
	if config.MemProfile {
		memFile := filepath.Join(config.OutputDir, fmt.Sprintf("mem_%s.prof", timestamp))

		stopFuncs = append(stopFuncs, func() {
			f, err := os.Create(memFile)
			if err != nil {
				mlog.Error("create mem profile file failed", zap.Error(err))
				return
			}
			defer f.Close()

			runtime.GC() // 强制 GC，获取准确的内存数据
			if err := pprof.WriteHeapProfile(f); err != nil {
				mlog.Error("write heap profile failed", zap.Error(err))
				return
			}
			mlog.Info("Memory profile saved", zap.String("file", memFile))
		})
	}

	// Goroutine 分析
	if config.GoroutineProfile {
		goroutineFile := filepath.Join(config.OutputDir, fmt.Sprintf("goroutine_%s.prof", timestamp))

		stopFuncs = append(stopFuncs, func() {
			f, err := os.Create(goroutineFile)
			if err != nil {
				mlog.Error("create goroutine profile file failed", zap.Error(err))
				return
			}
			defer f.Close()

			if err := pprof.Lookup("goroutine").WriteTo(f, 0); err != nil {
				mlog.Error("write goroutine profile failed", zap.Error(err))
				return
			}
			mlog.Info("Goroutine profile saved", zap.String("file", goroutineFile))
		})
	}

	// 阻塞分析
	if config.BlockProfile {
		runtime.SetBlockProfileRate(1) // 采样率 1

		blockFile := filepath.Join(config.OutputDir, fmt.Sprintf("block_%s.prof", timestamp))

		stopFuncs = append(stopFuncs, func() {
			f, err := os.Create(blockFile)
			if err != nil {
				mlog.Error("create block profile file failed", zap.Error(err))
				return
			}
			defer f.Close()

			if err := pprof.Lookup("block").WriteTo(f, 0); err != nil {
				mlog.Error("write block profile failed", zap.Error(err))
				return
			}
			mlog.Info("Block profile saved", zap.String("file", blockFile))
			runtime.SetBlockProfileRate(0) // 关闭采样
		})
	}

	// 互斥锁分析
	if config.MutexProfile {
		runtime.SetMutexProfileFraction(1) // 采样率 1

		mutexFile := filepath.Join(config.OutputDir, fmt.Sprintf("mutex_%s.prof", timestamp))

		stopFuncs = append(stopFuncs, func() {
			f, err := os.Create(mutexFile)
			if err != nil {
				mlog.Error("create mutex profile file failed", zap.Error(err))
				return
			}
			defer f.Close()

			if err := pprof.Lookup("mutex").WriteTo(f, 0); err != nil {
				mlog.Error("write mutex profile failed", zap.Error(err))
				return
			}
			mlog.Info("Mutex profile saved", zap.String("file", mutexFile))
			runtime.SetMutexProfileFraction(0) // 关闭采样
		})
	}

	// 返回停止函数
	stop = func() {
		for _, fn := range stopFuncs {
			fn()
		}
	}

	return stop, nil
}

// StartCPUProfile 启动 CPU 分析（简化版）
// 返回停止函数
func StartCPUProfile(duration time.Duration) (stop func(), err error) {
	config := DefaultPprofConfig
	config.ProfileDuration = duration
	config.MemProfile = false
	config.GoroutineProfile = false
	config.BlockProfile = false
	config.MutexProfile = false

	return StartProfiling(config)
}

// DumpHeapProfile 立即保存堆内存分析
func DumpHeapProfile(outputDir string) (string, error) {
	if outputDir == "" {
		outputDir = "./pprof"
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", fmt.Errorf("create pprof dir failed: %w", err)
	}

	timestamp := time.Now().Format("20060102_150405")
	filename := filepath.Join(outputDir, fmt.Sprintf("heap_dump_%s.prof", timestamp))

	f, err := os.Create(filename)
	if err != nil {
		return "", fmt.Errorf("create heap profile file failed: %w", err)
	}
	defer f.Close()

	runtime.GC()
	if err := pprof.WriteHeapProfile(f); err != nil {
		return "", fmt.Errorf("write heap profile failed: %w", err)
	}

	return filename, nil
}

// DumpGoroutineProfile 立即保存 Goroutine 分析
func DumpGoroutineProfile(outputDir string) (string, error) {
	if outputDir == "" {
		outputDir = "./pprof"
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", fmt.Errorf("create pprof dir failed: %w", err)
	}

	timestamp := time.Now().Format("20060102_150405")
	filename := filepath.Join(outputDir, fmt.Sprintf("goroutine_dump_%s.prof", timestamp))

	f, err := os.Create(filename)
	if err != nil {
		return "", fmt.Errorf("create goroutine profile file failed: %w", err)
	}
	defer f.Close()

	if err := pprof.Lookup("goroutine").WriteTo(f, 0); err != nil {
		return "", fmt.Errorf("write goroutine profile failed: %w", err)
	}

	return filename, nil
}

// ProfileWithContext 带上下文的性能分析
// 当 context 被取消时自动停止分析
func ProfileWithContext(ctx context.Context, config PprofConfig) error {
	stop, err := StartProfiling(config)
	if err != nil {
		return err
	}

	go func() {
		select {
		case <-ctx.Done():
			stop()
		}
	}()

	return nil
}

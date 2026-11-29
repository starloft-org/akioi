package judge

import (
	"fmt"
	"strings"

	"akioi/internal/config"
	"akioi/internal/model"
)

// Language 描述一门受支持语言的编译与运行方式，路径均为沙箱内路径。
type Language struct {
	Key  string
	Name string
	// SourceName 是源码在沙箱工作目录中的文件名，要求与语言习惯一致（Java 必须是 Main.java）。
	SourceName string
	// CompileArgs 是编译命令；解释型语言用它做语法检查，命令本身必须返回非零退出码表示失败。
	CompileArgs []string
	// RunCommand 是运行选手程序的完整命令，可含 {memory} 占位（替换为题目内存限制 MB）。
	RunCommand string
	// TimeFactor / MemoryFactor 是给解释型与带虚拟机的语言放宽的倍率：
	// 启动开销（JVM、解释器）不该算在选手的时间与内存上。
	TimeFactor   float64
	MemoryFactor float64
}

// SourceFile 返回源码在沙箱工作目录中的路径。
func (l Language) SourceFile() string { return "/work/" + l.SourceName }

// EffectiveTimeLimitMS 返回按语言倍率放宽后的时间限制。
func (l Language) EffectiveTimeLimitMS(base int) int {
	return scaleLimit(base, l.TimeFactor)
}

// EffectiveMemoryMB 返回按语言倍率放宽后的内存限制（用于沙箱 cgroup）。
func (l Language) EffectiveMemoryMB(base int) int {
	return scaleLimit(base, l.MemoryFactor)
}

func scaleLimit(base int, factor float64) int {
	if factor <= 1 {
		return base
	}
	return int(float64(base) * factor)
}

// ResolveLanguage 按语言标识返回编译与运行配置。
func ResolveLanguage(key string, cfg *config.JudgeConfig) (Language, error) {
	switch key {
	case model.LangCpp:
		args := []string{cfg.CppCompiler}
		if cfg.CppStd != "" {
			args = append(args, "-std="+cfg.CppStd)
		}
		args = append(args, splitFlags(cfg.CppFlags)...)
		args = append(args, "-o", "/work/main", "/work/main.cpp")
		return Language{
			Key:         model.LangCpp,
			Name:        "C++",
			SourceName:  "main.cpp",
			CompileArgs: args,
			RunCommand:  "/work/main",
		}, nil
	case model.LangC:
		args := []string{cfg.CCompiler}
		if cfg.CStd != "" {
			args = append(args, "-std="+cfg.CStd)
		}
		args = append(args, splitFlags(cfg.CFlags)...)
		args = append(args, "-lm", "-o", "/work/main", "/work/main.c")
		return Language{
			Key:         model.LangC,
			Name:        "C",
			SourceName:  "main.c",
			CompileArgs: args,
			RunCommand:  "/work/main",
		}, nil
	case model.LangPython:
		return Language{
			Key:        model.LangPython,
			Name:       "Python 3",
			SourceName: "main.py",
			// 先做字节码编译，把语法错误提前成编译错误，而不是运行时才暴露
			CompileArgs:  []string{cfg.PythonBin, "-m", "py_compile", "/work/main.py"},
			RunCommand:   cfg.PythonBin + " /work/main.py",
			TimeFactor:   3,
			MemoryFactor: 1.5,
		}, nil
	case model.LangJava:
		return Language{
			Key:        model.LangJava,
			Name:       "Java",
			SourceName: "Main.java",
			// -encoding UTF-8 保证源码里有中文注释时也能编译
			CompileArgs: []string{cfg.JavaCompiler, "-encoding", "UTF-8", "-d", "/work", "/work/Main.java"},
			// -Xmx 按题目内存限制设定堆大小，沙箱整体按倍率放宽以容纳 JVM 自身开销
			RunCommand:   cfg.JavaBin + " -XX:+UseSerialGC -Xss64m -Xmx{memory}m -Dfile.encoding=UTF-8 -cp /work Main",
			TimeFactor:   2,
			MemoryFactor: 2,
		}, nil
	case model.LangGo:
		// 沙箱根文件系统只读，必须把 Go 的构建缓存与工作目录放到可写的 /work 下
		return Language{
			Key:        model.LangGo,
			Name:       "Go",
			SourceName: "main.go",
			CompileArgs: []string{
				"env", "GOCACHE=/work/.gocache", "GOPATH=/work/.gopath", "GO111MODULE=off", "GOFLAGS=-mod=mod",
				cfg.GoBin, "build", "-o", "/work/main", "/work/main.go",
			},
			RunCommand: "/work/main",
		}, nil
	case model.LangPHP:
		return Language{
			Key:          model.LangPHP,
			Name:         "PHP",
			SourceName:   "main.php",
			CompileArgs:  []string{cfg.PHPBin, "-l", "/work/main.php"},
			RunCommand:   cfg.PHPBin + " /work/main.php",
			TimeFactor:   2,
			MemoryFactor: 1.5,
		}, nil
	}
	return Language{}, fmt.Errorf("不支持的语言: %s", key)
}

// runCommandFor 把运行命令里的 {memory} 占位替换成题目的内存限制。
func runCommandFor(lang Language, memoryLimitMB int) string {
	return strings.ReplaceAll(lang.RunCommand, "{memory}", fmt.Sprintf("%d", memoryLimitMB))
}

func splitFlags(s string) []string {
	var out []string
	field := ""
	for _, r := range s {
		if r == ' ' || r == '\t' {
			if field != "" {
				out = append(out, field)
				field = ""
			}
			continue
		}
		field += string(r)
	}
	if field != "" {
		out = append(out, field)
	}
	return out
}

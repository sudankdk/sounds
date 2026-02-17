package audio

import (
	"os/exec"
	"runtime"
)

func NewPlayer() Player {
	switch runtime.GOOS {
	case "darwin":
		return &cmdPlayer{baseCmd: "afplay", extraArgs: []string{}}
	case "linux":
		return &cmdPlayer{baseCmd: "aplay", extraArgs: []string{}}
	case "windows":
		return &cmdPlayer{baseCmd: "cmd", extraArgs: []string{"/c", "start"}}
	default:
		panic("unsupported OS")
	}
}

type cmdPlayer struct {
	baseCmd   string
	extraArgs []string
}

func (p *cmdPlayer) Play(path string) error {
	args := append(p.extraArgs, path)
	return exec.Command(p.baseCmd, args...).Run()
}

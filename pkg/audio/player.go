package audio

type Player interface {
	Play(path string) error
}

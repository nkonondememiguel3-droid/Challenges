package engine

type Config struct {
	Bs  int // read and write bs BYTE at the time (default to 512). It overrides ibs and obs.
	Ibs int // read ibs BYTE a the time (default to 512).
	Obs int // write obs BYTE a the time (default to 512).

	InputFile  string // read from FILE instead of stdin, meaning it defaults to stind.
	OutputFile string // write from FILE instead of stdout, meaning it default to stdout.
}


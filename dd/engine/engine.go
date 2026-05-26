package engine

import (
	"bufio"
	"io"
	"os"
)

type Engine struct {
	bs int // read and write bs BYTE at the time (default to 512). It overrides ibs and obs.
	ibs int // read ibs BYTE a the time (default to 512).
	obs int // write obs BYTE a the time (default to 512).

	ifStream *bufio.Reader // read from FILE instead of stdin, meaning it defaults to stind.
	ofStream *bufio.Writer // write from FILE instead of stdout, meaning it default to stdout.
}

func NewEngine(cfg *Config) (*Engine, error) {
	var input io.Reader = os.Stdin
	var output io.Writer = os.Stdout

	if cfg.InputFile != "" {
		file, err := os.Open(cfg.InputFile)
		if err != nil {
			return nil, err
		}

		input = file
	}

	if cfg.OutputFile != "" {
		file, err := os.Create(cfg.OutputFile)
		if err != nil {
			return nil, err
		}

		output = file
	}

	engine := &Engine{
		bs: cfg.Bs,
		ibs: cfg.Ibs,
		obs: cfg.Obs,

		ifStream: bufio.NewReader(input),
		ofStream: bufio.NewWriter(output),
	}

	return engine, nil
}

func (e *Engine) WriteBlock(data []byte) error {
	// TODO: For now, we write the same amount of byte a read does. We'll need to find a way to read a different amount than read later.
	_, err := e.ofStream.Write(data)
	return err
}

func (e *Engine) Flush() error {
	return e.ofStream.Flush()
}

func (e *Engine) ReadBlock() ([]byte, error) {
	buf := make([]byte, e.ibs)

	n, err := io.ReadFull(e.ifStream, buf)
	if err != nil {
		if err == io.EOF {
			return nil, io.EOF
		}

		if err == io.ErrUnexpectedEOF {
			return buf[:n], nil
		}

		return nil, err
	}

	return buf, nil
}

func (e *Engine) Run() error {
	for {
		data, err := e.ReadBlock()

		if err == io.EOF {
			break
		}

		if err != nil {
			return err
		}

		if err := e.WriteBlock(data); err != nil {
			return err
		}
	}

	return e.Flush()
}

// SetBs updates the amout of BYTE read and write at a time. overrides ibs and obs.
// func (e *Engine) SetBs(bs int) { 
// 	e.bs = bs;
// 	e.ibs = bs;
// 	e.obs = bs;
// }
//
// // SetIbs updates the amount of BYTE read at a time.
// func (e *Engine) SetIbs(ibs int) { e.ibs = ibs; }
//
// // SetObs updates the amount of BYTE write at a time.
// func (e *Engine) SetObs(obs int) { e.obs = obs; }
//
// // SetIfStream updates the file where the read the input.
// func (e *Engine) SetIfStream(ifStream *bufio.Reader) { e.ifStream = ifStream; }
//
// // SetOfStream updates the file where to write the output.
// func (e *Engine) SetOfStream(ofStream *bufio.Writer) { e.ofStream = ofStream; }
//

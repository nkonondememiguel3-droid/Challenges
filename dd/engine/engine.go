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

	pending []byte // pending byte left to write into ifStream.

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
	e.pending = append(e.pending, data...)

	for len(e.pending) >= e.obs {
		block := e.pending[:e.obs]

		_, err := e.ofStream.Write(block)
		if err != nil {
			return err
		}

		e.pending = e.pending[e.obs:]
	}

	return nil
}

func (e *Engine) flush() error {
	return e.ofStream.Flush()
}

func (e *Engine) finalize() error {
	if len(e.pending) > 0 {
		_, err := e.ofStream.Write(e.pending)
		if err != nil {
			return err
		}
	}

	return e.flush()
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

	return e.finalize()
}


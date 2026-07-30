package cbor2wtr

import (
	"context"

	fa "github.com/fxamacker/cbor/v2"
	cw "github.com/takanoriyanagitani/go-cbor2map2cbor4wasm"
)

type Encoder struct{ *fa.Encoder }

func (e Encoder) WriteAll(ctx context.Context, docs cw.CBORDocsBasic) error {
	for doc, err := range docs {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if nil != err {
			return err
		}

		eerr := e.Encoder.Encode(doc)
		if nil != eerr {
			return eerr
		}
	}

	return nil
}

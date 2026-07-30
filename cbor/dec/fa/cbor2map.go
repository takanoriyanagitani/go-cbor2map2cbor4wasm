package c2map

import (
	"errors"
	"io"

	fa "github.com/fxamacker/cbor/v2"
	cw "github.com/takanoriyanagitani/go-cbor2map2cbor4wasm"
)

type Decoder struct{ *fa.Decoder }

func (d Decoder) ToBasicMaps() cw.CBORDocsBasic {
	return func(yield func(cw.CBORMapBasic, error) bool) {
		var obj cw.CBORMapBasic
		for {
			err := d.Decoder.Decode(&obj)
			if errors.Is(err, io.EOF) {
				return
			}

			if !yield(obj, err) {
				return
			}
		}
	}
}

func ReaderToBasicMaps(rdr io.Reader) cw.CBORDocsBasic {
	dec := Decoder{Decoder: fa.NewDecoder(rdr)}
	return dec.ToBasicMaps()
}

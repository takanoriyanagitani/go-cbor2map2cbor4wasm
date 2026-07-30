package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"os"

	fa "github.com/fxamacker/cbor/v2"
	cw "github.com/takanoriyanagitani/go-cbor2map2cbor4wasm"
	fc "github.com/takanoriyanagitani/go-cbor2map2cbor4wasm/cbor/dec/fa"
	ec "github.com/takanoriyanagitani/go-cbor2map2cbor4wasm/cbor/enc/fa"
	wc "github.com/takanoriyanagitani/go-cbor2map2cbor4wasm/mapper/wasm/wazero/col"
	"github.com/tetratelabs/wazero"
)

var (
	ErrInvalidColumnType error = errors.New("invalid column type")
)

var wasmPath string = os.Getenv("ENV_WASM_PATH")

var funcName string = os.Getenv("ENV_WASM_FUNC_NAME")

var colType string = os.Getenv("ENV_COLUMN_TYPE")
var colName string = os.Getenv("ENV_COLUMN_NAME")

const wasmSizeMax int64 = 1048576

func getWasmBytes(sizeMax int64) func(string) ([]byte, error) {
	return func(wpath string) ([]byte, error) {
		wfile, err := os.Open(wpath)
		if nil != err {
			return nil, err
		}
		defer wfile.Close()
		lmtd := &io.LimitedReader{R: wfile, N: sizeMax}
		var buf bytes.Buffer
		_, err = io.Copy(&buf, lmtd)
		return buf.Bytes(), err
	}
}

func sub(ctx context.Context) error {
	var wrtm wazero.Runtime = wazero.NewRuntime(ctx)
	defer wrtm.Close(ctx)

	var wcfg wazero.ModuleConfig = wazero.NewModuleConfig()

	var path2wbytes func(string) ([]byte, error) = getWasmBytes(wasmSizeMax)
	wbytes, err := path2wbytes(wasmPath)
	if nil != err {
		return err
	}

	wcmp, err := wrtm.CompileModule(ctx, wbytes)
	if nil != err {
		return err
	}

	compiled := wc.Compiled{CompiledModule: wcmp}

	wmod, err := compiled.Instantiate(ctx, wrtm, wcfg)
	if nil != err {
		return err
	}

	wfunc, err := wmod.ToFunc(funcName)
	if nil != err {
		return err
	}

	var colname string = colName

	coltypMap := map[string]cw.MapperBasic{
		"f32": wfunc.ToBasicMapperF32(colname),
		"f64": wfunc.ToBasicMapperF64(colname),
		"i32": wfunc.ToBasicMapperI32(colname),
		"i64": wfunc.ToBasicMapperI64(colname),
		"u32": wfunc.ToBasicMapperU32(colname),
		"u64": wfunc.ToBasicMapperU64(colname),
	}

	mapd, ok := coltypMap[colType]
	if !ok {
		return ErrInvalidColumnType
	}

	var rdr io.Reader = bufio.NewReader(os.Stdin)
	var cdocs cw.CBORDocsBasic = fc.ReaderToBasicMaps(rdr)

	var mapdDocs cw.CBORDocsBasic = mapd.MapAll(ctx, cdocs)

	var bw *bufio.Writer = bufio.NewWriter(os.Stdout)
	cenc := fa.NewEncoder(bw)
	enc := ec.Encoder{Encoder: cenc}

	werr := enc.WriteAll(ctx, mapdDocs)

	return errors.Join(werr, bw.Flush())
}

func main() {
	err := sub(context.Background())
	if nil != err {
		log.Printf("%v\n", err)
	}
}

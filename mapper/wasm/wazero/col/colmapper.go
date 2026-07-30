package colmapper

import (
	"context"
	"errors"

	cw "github.com/takanoriyanagitani/go-cbor2map2cbor4wasm"
	"github.com/tetratelabs/wazero"
	wa "github.com/tetratelabs/wazero/api"
)

var (
	ErrResultCount error = errors.New("invalid result count")
	ErrFuncMissing error = errors.New("no such function")
)

type WasmFunc struct{ wa.Function }

func (f WasmFunc) CallU64(ctx context.Context, input uint64) (uint64, error) {
	results, err := f.Function.Call(ctx, input)
	if nil != err {
		return 0, err
	}

	if 1 != len(results) {
		return 0, ErrResultCount
	}

	return results[0], nil
}

func (f WasmFunc) CallI64(ctx context.Context, input int64) (int64, error) {
	var encoded uint64 = wa.EncodeI64(input)
	ures, err := f.CallU64(ctx, encoded)
	var decoded int64 = int64(ures)
	return decoded, err
}

func (f WasmFunc) CallF32(ctx context.Context, input float32) (float32, error) {
	var encoded uint64 = wa.EncodeF32(input)
	ures, err := f.CallU64(ctx, encoded)
	var decoded float32 = wa.DecodeF32(ures)
	return decoded, err
}

func (f WasmFunc) CallU32(ctx context.Context, input uint32) (uint32, error) {
	var encoded uint64 = wa.EncodeU32(input)
	ures, err := f.CallU64(ctx, encoded)
	var decoded uint32 = wa.DecodeU32(ures)
	return decoded, err
}

func (f WasmFunc) CallI32(ctx context.Context, input int32) (int32, error) {
	var encoded uint64 = wa.EncodeI32(input)
	ures, err := f.CallU64(ctx, encoded)
	var decoded int32 = wa.DecodeI32(ures)
	return decoded, err
}

func (f WasmFunc) CallF64(ctx context.Context, input float64) (float64, error) {
	var encoded uint64 = wa.EncodeF64(input)
	ures, err := f.CallU64(ctx, encoded)
	var decoded float64 = wa.DecodeF64(ures)
	return decoded, err
}

func (f WasmFunc) AsColumnMapperU64() cw.ColumnMapperNN[uint64] {
	return f.CallU64
}

func (f WasmFunc) AsColumnMapperI64() cw.ColumnMapperNN[int64] {
	return f.CallI64
}

func (f WasmFunc) AsColumnMapperF32() cw.ColumnMapperNN[float32] {
	return f.CallF32
}

func (f WasmFunc) AsColumnMapperU32() cw.ColumnMapperNN[uint32] {
	return f.CallU32
}

func (f WasmFunc) AsColumnMapperI32() cw.ColumnMapperNN[int32] {
	return f.CallI32
}

func (f WasmFunc) AsColumnMapperF64() cw.ColumnMapperNN[float64] {
	return f.CallF64
}

func (f WasmFunc) ToBasicMapperU64(colname string) cw.MapperBasic {
	var nnmap cw.ColumnMapperNN[uint64] = f.AsColumnMapperU64()
	var nmap cw.ColumnMapper[uint64] = nnmap.ToColumnMapperRejectNull()
	return nmap.ToBasicMapper(colname)
}

func (f WasmFunc) ToBasicMapperI32(colname string) cw.MapperBasic {
	var nnmap cw.ColumnMapperNN[int32] = f.AsColumnMapperI32()
	var nmap cw.ColumnMapper[int32] = nnmap.ToColumnMapperRejectNull()
	return nmap.ToBasicMapper(colname)
}

func (f WasmFunc) ToBasicMapperF32(colname string) cw.MapperBasic {
	var nnmap cw.ColumnMapperNN[float32] = f.AsColumnMapperF32()
	var nmap cw.ColumnMapper[float32] = nnmap.ToColumnMapperRejectNull()
	return nmap.ToBasicMapper(colname)
}

func (f WasmFunc) ToBasicMapperU32(colname string) cw.MapperBasic {
	var nnmap cw.ColumnMapperNN[uint32] = f.AsColumnMapperU32()
	var nmap cw.ColumnMapper[uint32] = nnmap.ToColumnMapperRejectNull()
	return nmap.ToBasicMapper(colname)
}

func (f WasmFunc) ToBasicMapperI64(colname string) cw.MapperBasic {
	var nnmap cw.ColumnMapperNN[int64] = f.AsColumnMapperI64()
	var nmap cw.ColumnMapper[int64] = nnmap.ToColumnMapperRejectNull()
	return nmap.ToBasicMapper(colname)
}

func (f WasmFunc) ToBasicMapperF64(colname string) cw.MapperBasic {
	var nnmap cw.ColumnMapperNN[float64] = f.AsColumnMapperF64()
	var nmap cw.ColumnMapper[float64] = nnmap.ToColumnMapperRejectNull()
	return nmap.ToBasicMapper(colname)
}

type WasmModule struct{ wa.Module }

func (m WasmModule) Close(ctx context.Context) error {
	return m.Module.Close(ctx)
}

func (m WasmModule) ToFunc(name string) (WasmFunc, error) {
	var wfun wa.Function = m.Module.ExportedFunction(name)
	if nil == wfun {
		return WasmFunc{}, ErrFuncMissing
	}

	return WasmFunc{Function: wfun}, nil
}

type Compiled struct{ wazero.CompiledModule }

func (c Compiled) Instantiate(
	ctx context.Context,
	rtm wazero.Runtime,
	cfg wazero.ModuleConfig,
) (WasmModule, error) {
	amod, err := rtm.InstantiateModule(ctx, c.CompiledModule, cfg)
	return WasmModule{Module: amod}, err
}

#!/bin/bash

bin="./cmd/cbor2map2cbor4wasm/cbor2map2cbor4wasm"

export ENV_WASM_PATH=./example.wasm
export ENV_WASM_FUNC_NAME=convert
export ENV_COLUMN_TYPE=u64
export ENV_COLUMN_NAME=timestamp

input1(){
	printf 'a3' | xxd -r -ps; ## a map w/ 3 pairs

	printf dhelo; ## key: "helo"
	printf dwrld; ## val: "wrld"

	printf dhhhh; ## key: "hhhh"
	printf dwwww; ## val: "wwww"

	printf itimestamp;                        ## key: "timestamp"
	printf '1b0000000000000009' | xxd -r -ps; ## val: 0x0000_0000_0000_0009
}

input2(){
	input1
	input1
}

input2 |
	"${bin}" |
	python3 -m cbor2.tool --sequence |
	jq

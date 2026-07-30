(module

	(global $gcnt (mut i64) (i64.const 0))

	(func $convert (export "convert") (param $original i64) (result i64)
		local.get $original
		global.get $gcnt
		i64.add
		global.get $gcnt i64.const 1 i64.add global.set $gcnt
	)

)

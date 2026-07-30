package cmapper4wasm

import (
	"context"
	"database/sql"
	"errors"
	"iter"
)

var (
	ErrRejectNull error = errors.New("null column rejected")
)

type CBORMapBasic map[string]any

type CBORDocsBasic iter.Seq2[CBORMapBasic, error]

type MapperBasic func(context.Context, CBORMapBasic) (CBORMapBasic, error)

func (b MapperBasic) And(other MapperBasic) MapperBasic {
	return func(ctx context.Context, obj CBORMapBasic) (CBORMapBasic, error) {
		conv1, err := b(ctx, obj)
		if nil != err {
			return nil, err
		}
		return other(ctx, conv1)
	}
}

func (b MapperBasic) MapAll(
	ctx context.Context,
	docs CBORDocsBasic,
) CBORDocsBasic {
	return func(yield func(CBORMapBasic, error) bool) {
		for obj, err := range docs {
			if nil != err {
				yield(obj, err)
				return
			}

			mapd, err := b(ctx, obj)
			if !yield(mapd, err) {
				return
			}
		}
	}
}

var MapperBasicIdent MapperBasic = func(
	_ context.Context,
	obj CBORMapBasic,
) (CBORMapBasic, error) {
	return obj, nil
}

type ColumnMapper[T any] func(context.Context, sql.Null[T]) (T, error)

func (c ColumnMapper[T]) ToBasicMapper(colname string) MapperBasic {
	return func(ctx context.Context, obj CBORMapBasic) (CBORMapBasic, error) {
		var oval sql.Null[T]
		aval, found := obj[colname]
		if !found {
			converted, err := c(ctx, oval)
			if nil != err {
				return nil, err
			}

			obj[colname] = converted
			return obj, nil
		}

		switch tval := aval.(type) {
		case T:
			converted, err := c(ctx, sql.Null[T]{Valid: true, V: tval})
			if nil != err {
				return nil, err
			}

			obj[colname] = converted
			return obj, nil
		default:
			converted, err := c(ctx, oval)
			if nil != err {
				return nil, err
			}
			obj[colname] = converted
			return obj, nil
		}
	}
}

type ColumnMapperNN[T any] func(context.Context, T) (T, error)

func (n ColumnMapperNN[T]) ToColumnMapperRejectNull() ColumnMapper[T] {
	return func(ctx context.Context, ocol sql.Null[T]) (T, error) {
		var ret T
		if !ocol.Valid {
			return ret, ErrRejectNull
		}

		var input T = ocol.V
		return n(ctx, input)
	}
}

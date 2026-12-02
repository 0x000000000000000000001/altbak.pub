module AppLibrary where

import Prelude

import Bench (runBench)
import Data.Foldable (for_)
import Data.Traversable (traverse)
import Effect (Effect)
import Effect.Console (log)
import Test.ArrayMap10000 as ArrayMap10000
import Test.ArrayFilter10000 as ArrayFilter10000
import Test.ArrayFoldlSum10000 as ArrayFoldlSum10000
import Test.ArraySortDescending10000 as ArraySortDescending10000
import Test.ArrayEqNeqLast10000 as ArrayEqNeqLast10000
import Test.ArrayAppend1000 as ArrayAppend1000
import Test.TraverseMaybe1000 as TraverseMaybe1000
import Test.TraverseMaybeFailFirst1000 as TraverseMaybeFailFirst1000
import Test.TraverseMaybeFailLast1000 as TraverseMaybeFailLast1000
import Test.StringCodeUnitsLengthUnicode1000 as StringCodeUnitsLengthUnicode1000
import Test.StringCodePointsLengthUnicode1000 as StringCodePointsLengthUnicode1000
import Test.StringIndexOfHit10000 as StringIndexOfHit10000
import Test.StringIndexOfMiss10000 as StringIndexOfMiss10000
import Test.StringTakeCodePointsUnicode1500 as StringTakeCodePointsUnicode1500
import Test.StringSplit1000 as StringSplit1000
import Test.StringConcat1000 as StringConcat1000
import Test.RecordSetSmall1000 as RecordSetSmall1000
import Test.RecordSetMedium1000 as RecordSetMedium1000
import Test.RecordSetLarge1000 as RecordSetLarge1000
import Test.STRefWrite10000 as STRefWrite10000
import Test.STRefModify10000 as STRefModify10000
import Test.EffectRefWrite10000 as EffectRefWrite10000
import Test.EffectRefModify10000 as EffectRefModify10000
import Test.PurePatternMatch10000 as PurePatternMatch10000
import Test.PureMutualRec1000 as PureMutualRec1000
import Test.PureAckermannCps33 as PureAckermannCps33
import Test.PureListCons100000 as PureListCons100000
import Test.ArrayMapMaybe10000 as ArrayMapMaybe10000
import Test.ArrayConcat100x100 as ArrayConcat100x100
import Test.ArrayZipUnzip10000 as ArrayZipUnzip10000
import Test.ArraySTPush10000 as ArraySTPush10000
import Test.STArrayPeekPoke10000 as STArrayPeekPoke10000
import Test.ForeignObjectFromFoldable1000 as ForeignObjectFromFoldable1000
import Test.ForeignObjectLookupLoop1000 as ForeignObjectLookupLoop1000
import Test.ForeignObjectUnion1000 as ForeignObjectUnion1000
import Test.ForeignObjectMapFilter1000 as ForeignObjectMapFilter1000
import Test.StringUnconsCountPrefix1k as StringUnconsCountPrefix1k
import Test.StringReplaceAll1k as StringReplaceAll1k
import Test.StringToLower1k as StringToLower1k
import Test.StringShowEscapes1k as StringShowEscapes1k
import Test.StringRegexTokenize1k as StringRegexTokenize1k
import Test.FoldableTraverseEffect1000 as FoldableTraverseEffect1000
import Test.FoldableFoldMapString100 as FoldableFoldMapString100
import Test.UnfoldableUnfoldrRange10000 as UnfoldableUnfoldrRange10000
import Test.ExceptionsTryLoop100 as ExceptionsTryLoop100
import Test.ExceptionsThrowCatchLoop100 as ExceptionsThrowCatchLoop100
import Test.IntFromStringLoop1000 as IntFromStringLoop1000
import Test.NumberMathChain10000 as NumberMathChain10000
import Test.RecordMergeShow1000 as RecordMergeShow1000
import Test.MapOrderedOps1000 as MapOrderedOps1000
import Test.AstRewrite10000 as AstRewrite10000
import Test.EnumFromTo10000 as EnumFromTo10000
import Test.FunctionsCurried5Loop10000 as FunctionsCurried5Loop10000
import Test.FunctionsUncurriedFn5Loop10000 as FunctionsUncurriedFn5Loop10000
import Test.NumberFromStringLoop1000 as NumberFromStringLoop1000
import Test.NumberShowLoop1000 as NumberShowLoop1000
import Test.FoldableFindLast10000 as FoldableFindLast10000
import Test.FoldableTraverseWithIndex10000 as FoldableTraverseWithIndex10000
import Test.ArrayNub1000 as ArrayNub1000
import Test.StringSort100 as StringSort100
import Test.StringFromCodePointArray1k as StringFromCodePointArray1k
import Test.LazyChain100 as LazyChain100
import Test.TransformersStateExceptEval1000 as TransformersStateExceptEval1000
import Test.TransformersReaderStateEffect1000 as TransformersReaderStateEffect1000
import Test.TransformersWriterTell1000 as TransformersWriterTell1000
import Test.EitherTraverse1000 as EitherTraverse1000
import Test.TailRecMEither10000 as TailRecMEither10000
import Test.TailRecMEffect10000 as TailRecMEffect10000
import Test.MapStringKeys1000 as MapStringKeys1000
import Test.MapCompositeKey1000 as MapCompositeKey1000
import Test.SetOps1000 as SetOps1000
import Test.ParserCombinatorExpr100 as ParserCombinatorExpr100
import Test.GraphBfsTopo500 as GraphBfsTopo500
import Test.ListPipeline10000 as ListPipeline10000
import Test.ListSortGroupBy2000 as ListSortGroupBy2000
import Test.ArraySortWithRecords2000 as ArraySortWithRecords2000
import Test.ArrayPartitionSpan5000 as ArrayPartitionSpan5000
import Test.ArraySTSpliceSort5000 as ArraySTSpliceSort5000
import Test.TypeclassGeneric2000 as TypeclassGeneric2000
import Test.TypeclassPolyDispatch10000 as TypeclassPolyDispatch10000
import Test.RecordBuilderRowOps1000 as RecordBuilderRowOps1000
import Test.IntBitsHash10000 as IntBitsHash10000
import Test.StringCharEnumFold2000 as StringCharEnumFold2000
import Test.StringRegexReplaceFn500 as StringRegexReplaceFn500
import Test.FoldableFoldMEffect5000 as FoldableFoldMEffect5000
import Test.ClosuresComposeChain5000 as ClosuresComposeChain5000
import Test.MapUnionWithAsymmetric2000 as MapUnionWithAsymmetric2000
import Test.AstTraverseState2000 as AstTraverseState2000
import Test.ListSortGuardStruct1000 as ListSortGuardStruct1000

type Case = { label :: String, prepare :: Effect (Effect Int) }

-- Keep this order and these labels aligned with ../bin/benchmark/library-cases.json.
-- Expected values are independent oracles rather than results learned from a warm-up.
cases :: Array Case
cases =
  [ { label: "array/map-10000", prepare: ArrayMap10000.prepare }
  , { label: "array/filter-10000", prepare: ArrayFilter10000.prepare }
  , { label: "array/foldl-sum-10000", prepare: ArrayFoldlSum10000.prepare }
  , { label: "array/sort-descending-10000", prepare: ArraySortDescending10000.prepare }
  , { label: "array/eq-neq-last-10000", prepare: ArrayEqNeqLast10000.prepare }
  , { label: "array/append-1000", prepare: ArrayAppend1000.prepare }
  , { label: "foldable/traverse-maybe-1000", prepare: TraverseMaybe1000.prepare }
  , { label: "foldable/traverse-maybe-fail-first-1000", prepare: TraverseMaybeFailFirst1000.prepare }
  , { label: "foldable/traverse-maybe-fail-last-1000", prepare: TraverseMaybeFailLast1000.prepare }
  , { label: "string/cu-length-unicode-1000", prepare: StringCodeUnitsLengthUnicode1000.prepare }
  , { label: "string/cp-length-unicode-1000", prepare: StringCodePointsLengthUnicode1000.prepare }
  , { label: "string/indexOf-hit-10000", prepare: StringIndexOfHit10000.prepare }
  , { label: "string/indexOf-miss-10000", prepare: StringIndexOfMiss10000.prepare }
  , { label: "string/cp-take-unicode-1500", prepare: StringTakeCodePointsUnicode1500.prepare }
  , { label: "string/split-1000", prepare: StringSplit1000.prepare }
  , { label: "string/concat-1000", prepare: StringConcat1000.prepare }
  , { label: "record/set-small-1000", prepare: RecordSetSmall1000.prepare }
  , { label: "record/set-medium-1000", prepare: RecordSetMedium1000.prepare }
  , { label: "record/set-large-1000", prepare: RecordSetLarge1000.prepare }
  , { label: "st/ref-write-10000", prepare: STRefWrite10000.prepare }
  , { label: "st/ref-modify-10000", prepare: STRefModify10000.prepare }
  , { label: "effect/ref-write-10000", prepare: EffectRefWrite10000.prepare }
  , { label: "effect/ref-modify-10000", prepare: EffectRefModify10000.prepare }
  , { label: "pure/pattern-match-10000", prepare: PurePatternMatch10000.prepare }
  , { label: "pure/mutual-rec-1000", prepare: PureMutualRec1000.prepare }
  , { label: "pure/ackermann-cps-3-3", prepare: PureAckermannCps33.prepare }
  , { label: "pure/list-cons-100000", prepare: PureListCons100000.prepare }
  , { label: "array/mapMaybe-10000", prepare: ArrayMapMaybe10000.prepare }
  , { label: "array/concat-100x100", prepare: ArrayConcat100x100.prepare }
  , { label: "array/zip-unzip-10000", prepare: ArrayZipUnzip10000.prepare }
  , { label: "array/st-push-10000", prepare: ArraySTPush10000.prepare }
  , { label: "st/array-peek-poke-10000", prepare: STArrayPeekPoke10000.prepare }
  , { label: "foreign-object/fromFoldable-1000", prepare: ForeignObjectFromFoldable1000.prepare }
  , { label: "foreign-object/lookup-loop-1000", prepare: ForeignObjectLookupLoop1000.prepare }
  , { label: "foreign-object/union-1000", prepare: ForeignObjectUnion1000.prepare }
  , { label: "foreign-object/map-filter-1000", prepare: ForeignObjectMapFilter1000.prepare }
  , { label: "string/uncons-countPrefix-1k", prepare: StringUnconsCountPrefix1k.prepare }
  , { label: "string/replace-all-1k", prepare: StringReplaceAll1k.prepare }
  , { label: "string/toLower-1k", prepare: StringToLower1k.prepare }
  , { label: "string/show-escapes-1k", prepare: StringShowEscapes1k.prepare }
  , { label: "string/regex-tokenize-1k", prepare: StringRegexTokenize1k.prepare }
  , { label: "foldable/traverse-effect-1000", prepare: FoldableTraverseEffect1000.prepare }
  , { label: "foldable/foldMap-string-100", prepare: FoldableFoldMapString100.prepare }
  , { label: "unfoldable/unfoldr-range-10000", prepare: UnfoldableUnfoldrRange10000.prepare }
  , { label: "exceptions/try-loop-100", prepare: ExceptionsTryLoop100.prepare }
  , { label: "exceptions/throw-catch-loop-100", prepare: ExceptionsThrowCatchLoop100.prepare }
  , { label: "int/fromString-loop-1000", prepare: IntFromStringLoop1000.prepare }
  , { label: "number/math-chain-10000", prepare: NumberMathChain10000.prepare }
  , { label: "record/merge-show-1000", prepare: RecordMergeShow1000.prepare }
  , { label: "map/ordered-ops-1000", prepare: MapOrderedOps1000.prepare }
  , { label: "ast/rewrite-10000", prepare: AstRewrite10000.prepare }
  , { label: "enum/enumFromTo-10000", prepare: EnumFromTo10000.prepare }
  , { label: "functions/curried-5-loop-10000", prepare: FunctionsCurried5Loop10000.prepare }
  , { label: "functions/uncurried-fn5-loop-10000", prepare: FunctionsUncurriedFn5Loop10000.prepare }
  , { label: "number/fromString-loop-1000", prepare: NumberFromStringLoop1000.prepare }
  , { label: "number/show-loop-1000", prepare: NumberShowLoop1000.prepare }
  , { label: "foldable/find-last-10000", prepare: FoldableFindLast10000.prepare }
  , { label: "foldable/traverseWithIndex-10000", prepare: FoldableTraverseWithIndex10000.prepare }
  , { label: "array/nub-1000", prepare: ArrayNub1000.prepare }
  , { label: "string/sort-100", prepare: StringSort100.prepare }
  , { label: "string/fromCodePointArray-1k", prepare: StringFromCodePointArray1k.prepare }
  , { label: "lazy/chain-100", prepare: LazyChain100.prepare }
  , { label: "transformers/state-except-eval-1000", prepare: TransformersStateExceptEval1000.prepare }
  , { label: "transformers/reader-state-effect-1000", prepare: TransformersReaderStateEffect1000.prepare }
  , { label: "transformers/writer-tell-1000", prepare: TransformersWriterTell1000.prepare }
  , { label: "either/traverse-either-1000", prepare: EitherTraverse1000.prepare }
  , { label: "tailrec/tailRecM-either-10000", prepare: TailRecMEither10000.prepare }
  , { label: "tailrec/tailRecM-effect-10000", prepare: TailRecMEffect10000.prepare }
  , { label: "map/string-keys-1000", prepare: MapStringKeys1000.prepare }
  , { label: "map/composite-key-1000", prepare: MapCompositeKey1000.prepare }
  , { label: "set/ops-1000", prepare: SetOps1000.prepare }
  , { label: "parser/combinator-expr-100", prepare: ParserCombinatorExpr100.prepare }
  , { label: "graph/bfs-topo-500", prepare: GraphBfsTopo500.prepare }
  , { label: "list/pipeline-10000", prepare: ListPipeline10000.prepare }
  , { label: "list/sort-groupby-2000", prepare: ListSortGroupBy2000.prepare }
  , { label: "array/sortWith-records-2000", prepare: ArraySortWithRecords2000.prepare }
  , { label: "array/partition-span-5000", prepare: ArrayPartitionSpan5000.prepare }
  , { label: "array/st-splice-sort-5000", prepare: ArraySTSpliceSort5000.prepare }
  , { label: "typeclass/generic-eq-ord-show-2000", prepare: TypeclassGeneric2000.prepare }
  , { label: "typeclass/polymorphic-dispatch-10000", prepare: TypeclassPolyDispatch10000.prepare }
  , { label: "record/builder-rowops-1000", prepare: RecordBuilderRowOps1000.prepare }
  , { label: "int/bits-hash-10000", prepare: IntBitsHash10000.prepare }
  , { label: "string/char-enum-fold-2000", prepare: StringCharEnumFold2000.prepare }
  , { label: "string/regex-replace-fn-500", prepare: StringRegexReplaceFn500.prepare }
  , { label: "foldable/foldM-effect-5000", prepare: FoldableFoldMEffect5000.prepare }
  , { label: "closures/compose-chain-5000", prepare: ClosuresComposeChain5000.prepare }
  , { label: "map/union-with-asymmetric-2000", prepare: MapUnionWithAsymmetric2000.prepare }
  , { label: "ast/traverse-state-2000", prepare: AstTraverseState2000.prepare }
  , { label: "list/sort-guard-struct-1000", prepare: ListSortGuardStruct1000.prepare }
  ]

main :: Effect Unit
main = do
  log "Preparing library fixtures outside the measured actions..."
  prepared <- traverse (\item -> do
    act <- item.prepare
    pure { label: item.label, act }) cases
  log "Global warm-up in progress..."
  for_ [1, 2, 3] \_ ->
    for_ prepared \item -> void item.act
  log "Global warm-up complete. Starting library benchmarks..."
  for_ prepared \item -> void $ runBench (log item.label) item.act

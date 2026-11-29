package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Test_ArrayIndexing_nativeReads gopurs_runtime.Value
var once_Test_ArrayIndexing_nativeReads sync.Once
func Get_Test_ArrayIndexing_nativeReads() gopurs_runtime.Value {
	once_Test_ArrayIndexing_nativeReads.Do(func() {
		cache_Test_ArrayIndexing_nativeReads = gopurs_runtime.Func4(func(source_0_box gopurs_runtime.Value, size_1_box gopurs_runtime.Value, count_2_box gopurs_runtime.Value, start_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Int(Call_Test_ArrayIndexing_nativeReads(gopurs_runtime.UnboxIntArray(source_0_box), size_1_box.IntVal, count_2_box.IntVal, start_3_box.IntVal))
})
	})
	return cache_Test_ArrayIndexing_nativeReads
}

var cache_Test_ArrayIndexing_boxedReads gopurs_runtime.Value
var once_Test_ArrayIndexing_boxedReads sync.Once
func Get_Test_ArrayIndexing_boxedReads() gopurs_runtime.Value {
	once_Test_ArrayIndexing_boxedReads.Do(func() {
		cache_Test_ArrayIndexing_boxedReads = gopurs_runtime.Func4(func(source_0_box gopurs_runtime.Value, size_1_box gopurs_runtime.Value, count_2_box gopurs_runtime.Value, start_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Int(Call_Test_ArrayIndexing_boxedReads(source_0_box, size_1_box.IntVal, count_2_box.IntVal, start_3_box.IntVal))
})
	})
	return cache_Test_ArrayIndexing_boxedReads
}

func Call_Test_ArrayIndexing_nativeReads(source_0 []int64, size_1 int64, count_2 int64, start_3 int64) int64 {
var Call_local_Test_ArrayIndexing_go__3341469435_4_0_0 func(int64, int64, int64) int64 = func(remaining_5_loop int64, index_6_loop int64, checksum_7_loop int64) int64 {
if (((remaining_5_loop) == (int64(int32(remaining_5_loop)))) && ((index_6_loop) == (int64(int32(index_6_loop))))) && ((checksum_7_loop) == (int64(int32(checksum_7_loop)))) {
return func() int64 {
remaining_5_loop := int32(remaining_5_loop)
_ = remaining_5_loop
index_6_loop := int32(index_6_loop)
_ = index_6_loop
checksum_7_loop := int32(checksum_7_loop)
_ = checksum_7_loop
go__3341469435_4_0_0:
for {
if false { continue go__3341469435_4_0_0 }
remaining_5 := remaining_5_loop
_ = remaining_5
index_6 := index_6_loop
_ = index_6
checksum_7 := checksum_7_loop
_ = checksum_7
var __t5 int64
{
if (remaining_5) == (int32(0)) {
__t5 = int64(checksum_7)
goto end_branch_5
} else {

}
}
{
var __t2 int64
{
if (int64((index_6) + (int32(1)))) == (size_1) {
__t2 = int64(0)
goto end_branch_2
} else {

}
}
{
__t2 = int64((index_6) + (int32(1)))
}
end_branch_2:
arrayUnsafe_value_3 := source_0
_ = arrayUnsafe_value_3
arrayUnsafe_source_3 := arrayUnsafe_value_3
_ = arrayUnsafe_source_3
arrayUnsafe_index_4 := int64(index_6)
_ = arrayUnsafe_index_4
remaining_5_loop = (remaining_5) - (int32(1))
index_6_loop = int32(__t2)
checksum_7_loop = (checksum_7) + (int32(((arrayUnsafe_source_3))[arrayUnsafe_index_4]))
continue go__3341469435_4_0_0
__t5 = func() int64 { panic("unreachable") }()
}
end_branch_5:
return __t5
}
}()
} else {

}
go__3341469435_4_0_0:
for {
if false { continue go__3341469435_4_0_0 }
var remaining_5 int64 = remaining_5_loop
_ = remaining_5
var index_6 int64 = index_6_loop
_ = index_6
var checksum_7 int64 = checksum_7_loop
_ = checksum_7
var __t5 int64
{
if (remaining_5) == (int64(0)) {
__t5 = checksum_7
goto end_branch_5
} else {

}
}
{
var __t2 int64
{
if (gopurs_runtime.IntAdd(index_6, int64(1))) == (size_1) {
__t2 = int64(0)
goto end_branch_2
} else {

}
}
{
__t2 = gopurs_runtime.IntAdd(index_6, int64(1))
}
end_branch_2:
arrayUnsafe_value_3 := source_0
_ = arrayUnsafe_value_3
arrayUnsafe_source_3 := arrayUnsafe_value_3
_ = arrayUnsafe_source_3
arrayUnsafe_index_4 := index_6
_ = arrayUnsafe_index_4
remaining_5_loop = gopurs_runtime.IntSub(remaining_5, int64(1))
index_6_loop = __t2
checksum_7_loop = gopurs_runtime.IntAdd(checksum_7, ((arrayUnsafe_source_3))[arrayUnsafe_index_4])
continue go__3341469435_4_0_0
__t5 = func() int64 { panic("unreachable") }()
}
end_branch_5:
return __t5
}
}
_ = Call_local_Test_ArrayIndexing_go__3341469435_4_0_0
return Call_local_Test_ArrayIndexing_go__3341469435_4_0_0(count_2, start_3, int64(0))
}

func Call_Test_ArrayIndexing_boxedReads(source_0 gopurs_runtime.Value, size_1 int64, count_2 int64, start_3 int64) int64 {
var Call_local_Test_ArrayIndexing_go__3341469435_4_0_2 func(int64, int64, int64) int64 = func(remaining_5_loop int64, index_6_loop int64, checksum_7_loop int64) int64 {
if (((remaining_5_loop) == (int64(int32(remaining_5_loop)))) && ((index_6_loop) == (int64(int32(index_6_loop))))) && ((checksum_7_loop) == (int64(int32(checksum_7_loop)))) {
if (source_0.Type) == (gopurs_runtime.TypeInt32Array) {
return func() int64 {
remaining_5_loop := int32(remaining_5_loop)
_ = remaining_5_loop
index_6_loop := int32(index_6_loop)
_ = index_6_loop
checksum_7_loop := int32(checksum_7_loop)
_ = checksum_7_loop
__gopurs_hoisted_source_0 := *(*[]int32)(source_0.UnsafePtr)
_ = __gopurs_hoisted_source_0
go__3341469435_4_0_2:
for {
if false { continue go__3341469435_4_0_2 }
remaining_5 := remaining_5_loop
_ = remaining_5
index_6 := index_6_loop
_ = index_6
checksum_7 := checksum_7_loop
_ = checksum_7
var __t5 int64
{
if (remaining_5) == (int32(0)) {
__t5 = int64(checksum_7)
goto end_branch_5
} else {

}
}
{
var __t2 int64
{
if (int64((index_6) + (int32(1)))) == (size_1) {
__t2 = int64(0)
goto end_branch_2
} else {

}
}
{
__t2 = int64((index_6) + (int32(1)))
}
end_branch_2:
arrayUnsafe_value_3 := source_0
_ = arrayUnsafe_value_3
arrayUnsafe_index_4 := int64(index_6)
_ = arrayUnsafe_index_4
remaining_5_loop = (remaining_5) - (int32(1))
index_6_loop = int32(__t2)
checksum_7_loop = (checksum_7) + ((__gopurs_hoisted_source_0)[int(arrayUnsafe_index_4)])
continue go__3341469435_4_0_2
__t5 = func() int64 { panic("unreachable") }()
}
end_branch_5:
return __t5
}
}()
} else {

}
if (source_0.Type) == (gopurs_runtime.TypeIntArray) {
return func() int64 {
remaining_5_loop := int32(remaining_5_loop)
_ = remaining_5_loop
index_6_loop := int32(index_6_loop)
_ = index_6_loop
checksum_7_loop := int32(checksum_7_loop)
_ = checksum_7_loop
__gopurs_hoisted_source_0 := *(*[]int64)(source_0.UnsafePtr)
_ = __gopurs_hoisted_source_0
go__3341469435_4_0_2:
for {
if false { continue go__3341469435_4_0_2 }
remaining_5 := remaining_5_loop
_ = remaining_5
index_6 := index_6_loop
_ = index_6
checksum_7 := checksum_7_loop
_ = checksum_7
var __t5 int64
{
if (remaining_5) == (int32(0)) {
__t5 = int64(checksum_7)
goto end_branch_5
} else {

}
}
{
var __t2 int64
{
if (int64((index_6) + (int32(1)))) == (size_1) {
__t2 = int64(0)
goto end_branch_2
} else {

}
}
{
__t2 = int64((index_6) + (int32(1)))
}
end_branch_2:
arrayUnsafe_value_3 := source_0
_ = arrayUnsafe_value_3
arrayUnsafe_index_4 := int64(index_6)
_ = arrayUnsafe_index_4
remaining_5_loop = (remaining_5) - (int32(1))
index_6_loop = int32(__t2)
checksum_7_loop = (checksum_7) + (int32((__gopurs_hoisted_source_0)[int(arrayUnsafe_index_4)]))
continue go__3341469435_4_0_2
__t5 = func() int64 { panic("unreachable") }()
}
end_branch_5:
return __t5
}
}()
} else {

}
if (source_0.Type) == (gopurs_runtime.TypeArray) {
return func() int64 {
remaining_5_loop := int32(remaining_5_loop)
_ = remaining_5_loop
index_6_loop := int32(index_6_loop)
_ = index_6_loop
checksum_7_loop := int32(checksum_7_loop)
_ = checksum_7_loop
__gopurs_hoisted_source_0 := *(*[]gopurs_runtime.Value)(source_0.UnsafePtr)
_ = __gopurs_hoisted_source_0
go__3341469435_4_0_2:
for {
if false { continue go__3341469435_4_0_2 }
remaining_5 := remaining_5_loop
_ = remaining_5
index_6 := index_6_loop
_ = index_6
checksum_7 := checksum_7_loop
_ = checksum_7
var __t5 int64
{
if (remaining_5) == (int32(0)) {
__t5 = int64(checksum_7)
goto end_branch_5
} else {

}
}
{
var __t2 int64
{
if (int64((index_6) + (int32(1)))) == (size_1) {
__t2 = int64(0)
goto end_branch_2
} else {

}
}
{
__t2 = int64((index_6) + (int32(1)))
}
end_branch_2:
arrayUnsafe_value_3 := source_0
_ = arrayUnsafe_value_3
arrayUnsafe_index_4 := int64(index_6)
_ = arrayUnsafe_index_4
remaining_5_loop = (remaining_5) - (int32(1))
index_6_loop = int32(__t2)
checksum_7_loop = (checksum_7) + (int32((__gopurs_hoisted_source_0)[int(arrayUnsafe_index_4)].IntVal))
continue go__3341469435_4_0_2
__t5 = func() int64 { panic("unreachable") }()
}
end_branch_5:
return __t5
}
}()
} else {

}
return func() int64 {
remaining_5_loop := int32(remaining_5_loop)
_ = remaining_5_loop
index_6_loop := int32(index_6_loop)
_ = index_6_loop
checksum_7_loop := int32(checksum_7_loop)
_ = checksum_7_loop
go__3341469435_4_0_2:
for {
if false { continue go__3341469435_4_0_2 }
remaining_5 := remaining_5_loop
_ = remaining_5
index_6 := index_6_loop
_ = index_6
checksum_7 := checksum_7_loop
_ = checksum_7
var __t5 int64
{
if (remaining_5) == (int32(0)) {
__t5 = int64(checksum_7)
goto end_branch_5
} else {

}
}
{
var __t2 int64
{
if (int64((index_6) + (int32(1)))) == (size_1) {
__t2 = int64(0)
goto end_branch_2
} else {

}
}
{
__t2 = int64((index_6) + (int32(1)))
}
end_branch_2:
arrayUnsafe_value_3 := source_0
_ = arrayUnsafe_value_3
arrayUnsafe_index_4 := int64(index_6)
_ = arrayUnsafe_index_4
remaining_5_loop = (remaining_5) - (int32(1))
index_6_loop = int32(__t2)
checksum_7_loop = (checksum_7) + (int32(gopurs_runtime.ArrayAccess(arrayUnsafe_value_3, int(arrayUnsafe_index_4)).IntVal))
continue go__3341469435_4_0_2
__t5 = func() int64 { panic("unreachable") }()
}
end_branch_5:
return __t5
}
}()
} else {

}
if (source_0.Type) == (gopurs_runtime.TypeInt32Array) {
return func() int64 {
__gopurs_hoisted_source_0 := *(*[]int32)(source_0.UnsafePtr)
_ = __gopurs_hoisted_source_0
go__3341469435_4_0_2:
for {
if false { continue go__3341469435_4_0_2 }
var remaining_5 int64 = remaining_5_loop
_ = remaining_5
var index_6 int64 = index_6_loop
_ = index_6
var checksum_7 int64 = checksum_7_loop
_ = checksum_7
var __t5 int64
{
if (remaining_5) == (int64(0)) {
__t5 = checksum_7
goto end_branch_5
} else {

}
}
{
var __t2 int64
{
if (gopurs_runtime.IntAdd(index_6, int64(1))) == (size_1) {
__t2 = int64(0)
goto end_branch_2
} else {

}
}
{
__t2 = gopurs_runtime.IntAdd(index_6, int64(1))
}
end_branch_2:
arrayUnsafe_value_3 := source_0
_ = arrayUnsafe_value_3
arrayUnsafe_index_4 := index_6
_ = arrayUnsafe_index_4
remaining_5_loop = gopurs_runtime.IntSub(remaining_5, int64(1))
index_6_loop = __t2
checksum_7_loop = gopurs_runtime.IntAdd(checksum_7, int64((__gopurs_hoisted_source_0)[int(arrayUnsafe_index_4)]))
continue go__3341469435_4_0_2
__t5 = func() int64 { panic("unreachable") }()
}
end_branch_5:
return __t5
}
}()
} else {

}
if (source_0.Type) == (gopurs_runtime.TypeIntArray) {
return func() int64 {
__gopurs_hoisted_source_0 := *(*[]int64)(source_0.UnsafePtr)
_ = __gopurs_hoisted_source_0
go__3341469435_4_0_2:
for {
if false { continue go__3341469435_4_0_2 }
var remaining_5 int64 = remaining_5_loop
_ = remaining_5
var index_6 int64 = index_6_loop
_ = index_6
var checksum_7 int64 = checksum_7_loop
_ = checksum_7
var __t5 int64
{
if (remaining_5) == (int64(0)) {
__t5 = checksum_7
goto end_branch_5
} else {

}
}
{
var __t2 int64
{
if (gopurs_runtime.IntAdd(index_6, int64(1))) == (size_1) {
__t2 = int64(0)
goto end_branch_2
} else {

}
}
{
__t2 = gopurs_runtime.IntAdd(index_6, int64(1))
}
end_branch_2:
arrayUnsafe_value_3 := source_0
_ = arrayUnsafe_value_3
arrayUnsafe_index_4 := index_6
_ = arrayUnsafe_index_4
remaining_5_loop = gopurs_runtime.IntSub(remaining_5, int64(1))
index_6_loop = __t2
checksum_7_loop = gopurs_runtime.IntAdd(checksum_7, (__gopurs_hoisted_source_0)[int(arrayUnsafe_index_4)])
continue go__3341469435_4_0_2
__t5 = func() int64 { panic("unreachable") }()
}
end_branch_5:
return __t5
}
}()
} else {

}
if (source_0.Type) == (gopurs_runtime.TypeArray) {
return func() int64 {
__gopurs_hoisted_source_0 := *(*[]gopurs_runtime.Value)(source_0.UnsafePtr)
_ = __gopurs_hoisted_source_0
go__3341469435_4_0_2:
for {
if false { continue go__3341469435_4_0_2 }
var remaining_5 int64 = remaining_5_loop
_ = remaining_5
var index_6 int64 = index_6_loop
_ = index_6
var checksum_7 int64 = checksum_7_loop
_ = checksum_7
var __t5 int64
{
if (remaining_5) == (int64(0)) {
__t5 = checksum_7
goto end_branch_5
} else {

}
}
{
var __t2 int64
{
if (gopurs_runtime.IntAdd(index_6, int64(1))) == (size_1) {
__t2 = int64(0)
goto end_branch_2
} else {

}
}
{
__t2 = gopurs_runtime.IntAdd(index_6, int64(1))
}
end_branch_2:
arrayUnsafe_value_3 := source_0
_ = arrayUnsafe_value_3
arrayUnsafe_index_4 := index_6
_ = arrayUnsafe_index_4
remaining_5_loop = gopurs_runtime.IntSub(remaining_5, int64(1))
index_6_loop = __t2
checksum_7_loop = gopurs_runtime.IntAdd(checksum_7, (__gopurs_hoisted_source_0)[int(arrayUnsafe_index_4)].IntVal)
continue go__3341469435_4_0_2
__t5 = func() int64 { panic("unreachable") }()
}
end_branch_5:
return __t5
}
}()
} else {

}
go__3341469435_4_0_2:
for {
if false { continue go__3341469435_4_0_2 }
var remaining_5 int64 = remaining_5_loop
_ = remaining_5
var index_6 int64 = index_6_loop
_ = index_6
var checksum_7 int64 = checksum_7_loop
_ = checksum_7
var __t5 int64
{
if (remaining_5) == (int64(0)) {
__t5 = checksum_7
goto end_branch_5
} else {

}
}
{
var __t2 int64
{
if (gopurs_runtime.IntAdd(index_6, int64(1))) == (size_1) {
__t2 = int64(0)
goto end_branch_2
} else {

}
}
{
__t2 = gopurs_runtime.IntAdd(index_6, int64(1))
}
end_branch_2:
arrayUnsafe_value_3 := source_0
_ = arrayUnsafe_value_3
arrayUnsafe_index_4 := index_6
_ = arrayUnsafe_index_4
remaining_5_loop = gopurs_runtime.IntSub(remaining_5, int64(1))
index_6_loop = __t2
checksum_7_loop = gopurs_runtime.IntAdd(checksum_7, gopurs_runtime.ArrayAccess(arrayUnsafe_value_3, int(arrayUnsafe_index_4)).IntVal)
continue go__3341469435_4_0_2
__t5 = func() int64 { panic("unreachable") }()
}
end_branch_5:
return __t5
}
}
_ = Call_local_Test_ArrayIndexing_go__3341469435_4_0_2
return Call_local_Test_ArrayIndexing_go__3341469435_4_0_2(count_2, start_3, int64(0))
}



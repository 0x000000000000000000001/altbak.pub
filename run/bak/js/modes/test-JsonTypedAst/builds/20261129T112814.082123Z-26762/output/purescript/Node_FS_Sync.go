package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Node_FS_Sync_show gopurs_runtime.Value
var once_Node_FS_Sync_show sync.Once
func Get_Node_FS_Sync_show() gopurs_runtime.Value {
	once_Node_FS_Sync_show.Do(func() {
		cache_Node_FS_Sync_show = Get_Data_Show_show__2181193092()
	})
	return cache_Node_FS_Sync_show
}

var cache_Node_FS_Sync_compose gopurs_runtime.Value
var once_Node_FS_Sync_compose sync.Once
func Get_Node_FS_Sync_compose() gopurs_runtime.Value {
	once_Node_FS_Sync_compose.Do(func() {
		cache_Node_FS_Sync_compose = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Node_FS_Sync_compose
}

var cache_Node_FS_Sync_div gopurs_runtime.Value
var once_Node_FS_Sync_div sync.Once
func Get_Node_FS_Sync_div() gopurs_runtime.Value {
	once_Node_FS_Sync_div.Do(func() {
		cache_Node_FS_Sync_div = Get_Data_EuclideanRing_div__478053998()
	})
	return cache_Node_FS_Sync_div
}

var cache_Node_FS_Sync_bind gopurs_runtime.Value
var once_Node_FS_Sync_bind sync.Once
func Get_Node_FS_Sync_bind() gopurs_runtime.Value {
	once_Node_FS_Sync_bind.Do(func() {
		cache_Node_FS_Sync_bind = Get_Control_Bind_bind__2633021460()
	})
	return cache_Node_FS_Sync_bind
}

var cache_Node_FS_Sync_go__map gopurs_runtime.Value
var once_Node_FS_Sync_go__map sync.Once
func Get_Node_FS_Sync_go__map() gopurs_runtime.Value {
	once_Node_FS_Sync_go__map.Do(func() {
		cache_Node_FS_Sync_go__map = Get_Data_Functor_map__250931867()
	})
	return cache_Node_FS_Sync_go__map
}

var cache_Node_FS_Sync_writeTextFile gopurs_runtime.Value
var once_Node_FS_Sync_writeTextFile sync.Once
func Get_Node_FS_Sync_writeTextFile() gopurs_runtime.Value {
	once_Node_FS_Sync_writeTextFile.Do(func() {
		cache_Node_FS_Sync_writeTextFile = gopurs_runtime.Func3(func(encoding_0_box gopurs_runtime.Value, file_1_box gopurs_runtime.Value, text_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_writeTextFile(uint32(encoding_0_box.IntVal), file_1_box.StrVal(), text_2_box.StrVal())
})
	})
	return cache_Node_FS_Sync_writeTextFile
}

var cache_Node_FS_Sync_writeFile gopurs_runtime.Value
var once_Node_FS_Sync_writeFile sync.Once
func Get_Node_FS_Sync_writeFile() gopurs_runtime.Value {
	once_Node_FS_Sync_writeFile.Do(func() {
		cache_Node_FS_Sync_writeFile = gopurs_runtime.Func2(func(file_0_box gopurs_runtime.Value, buff_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_writeFile(file_0_box.StrVal(), buff_1_box)
})
	})
	return cache_Node_FS_Sync_writeFile
}

var cache_Node_FS_Sync_utimes gopurs_runtime.Value
var once_Node_FS_Sync_utimes sync.Once
func Get_Node_FS_Sync_utimes() gopurs_runtime.Value {
	once_Node_FS_Sync_utimes.Do(func() {
		cache_Node_FS_Sync_utimes = gopurs_runtime.Func3(func(file_0_box gopurs_runtime.Value, atime_1_box gopurs_runtime.Value, mtime_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_utimes(file_0_box.StrVal(), gopurs_runtime.CoerceToStruct[Constructor_Data_DateTime_DateTime](atime_1_box), gopurs_runtime.CoerceToStruct[Constructor_Data_DateTime_DateTime](mtime_2_box))
})
	})
	return cache_Node_FS_Sync_utimes
}

var cache_Node_FS_Sync_unlink gopurs_runtime.Value
var once_Node_FS_Sync_unlink sync.Once
func Get_Node_FS_Sync_unlink() gopurs_runtime.Value {
	once_Node_FS_Sync_unlink.Do(func() {
		cache_Node_FS_Sync_unlink = gopurs_runtime.Func(func(file_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_unlink(file_0_box.StrVal())
})
	})
	return cache_Node_FS_Sync_unlink
}

var cache_Node_FS_Sync_truncate gopurs_runtime.Value
var once_Node_FS_Sync_truncate sync.Once
func Get_Node_FS_Sync_truncate() gopurs_runtime.Value {
	once_Node_FS_Sync_truncate.Do(func() {
		cache_Node_FS_Sync_truncate = gopurs_runtime.Func2(func(file_0_box gopurs_runtime.Value, len_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_truncate(file_0_box.StrVal(), len_1_box.IntVal)
})
	})
	return cache_Node_FS_Sync_truncate
}

var cache_Node_FS_Sync_symlink gopurs_runtime.Value
var once_Node_FS_Sync_symlink sync.Once
func Get_Node_FS_Sync_symlink() gopurs_runtime.Value {
	once_Node_FS_Sync_symlink.Do(func() {
		cache_Node_FS_Sync_symlink = gopurs_runtime.Func3(func(src_0_box gopurs_runtime.Value, dst_1_box gopurs_runtime.Value, ty_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_symlink(src_0_box.StrVal(), dst_1_box.StrVal(), uint32(ty_2_box.IntVal))
})
	})
	return cache_Node_FS_Sync_symlink
}

var cache_Node_FS_Sync_stat gopurs_runtime.Value
var once_Node_FS_Sync_stat sync.Once
func Get_Node_FS_Sync_stat() gopurs_runtime.Value {
	once_Node_FS_Sync_stat.Do(func() {
		cache_Node_FS_Sync_stat = gopurs_runtime.Func(func(file_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_stat(file_0_box.StrVal())
})
	})
	return cache_Node_FS_Sync_stat
}

var cache_Node_FS_Sync_rmdir_prime_ gopurs_runtime.Value
var once_Node_FS_Sync_rmdir_prime_ sync.Once
func Get_Node_FS_Sync_rmdir_prime_() gopurs_runtime.Value {
	once_Node_FS_Sync_rmdir_prime_.Do(func() {
		cache_Node_FS_Sync_rmdir_prime_ = gopurs_runtime.Func2(func(path_0_box gopurs_runtime.Value, opts_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_rmdir_prime_(path_0_box.StrVal(), func() struct{
	maxRetries int64
	retryDelay int64
/*gopurs:record-v1:2:006d006100780052006500740072006900650073,0072006500740072007900440065006c00610079*/
} {
					orig := opts_1_box
					_ = orig
					clone := struct{
	maxRetries int64
	retryDelay int64
/*gopurs:record-v1:2:006d006100780052006500740072006900650073,0072006500740072007900440065006c00610079*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "maxRetries" && recordProjection_keys.K1 == "retryDelay" {
clone.maxRetries = recordProjection_value0
clone.retryDelay = recordProjection_value1
return clone
}
}
					clone.maxRetries = gopurs_runtime.RecordGet(orig, "maxRetries").IntVal
					clone.retryDelay = gopurs_runtime.RecordGet(orig, "retryDelay").IntVal
					return clone
				}())
})
	})
	return cache_Node_FS_Sync_rmdir_prime_
}

var cache_Node_FS_Sync_rmdir gopurs_runtime.Value
var once_Node_FS_Sync_rmdir sync.Once
func Get_Node_FS_Sync_rmdir() gopurs_runtime.Value {
	once_Node_FS_Sync_rmdir.Do(func() {
		cache_Node_FS_Sync_rmdir = gopurs_runtime.Func(func(path_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_rmdir(path_0_box.StrVal())
})
	})
	return cache_Node_FS_Sync_rmdir
}

var cache_Node_FS_Sync_rm_prime_ gopurs_runtime.Value
var once_Node_FS_Sync_rm_prime_ sync.Once
func Get_Node_FS_Sync_rm_prime_() gopurs_runtime.Value {
	once_Node_FS_Sync_rm_prime_.Do(func() {
		cache_Node_FS_Sync_rm_prime_ = gopurs_runtime.Func2(func(path_0_box gopurs_runtime.Value, opts_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_rm_prime_(path_0_box.StrVal(), func() struct{
	force bool
	maxRetries int64
	recursive bool
	retryDelay int64
/*gopurs:record-v1:4:0066006f007200630065,006d006100780052006500740072006900650073,007200650063007500720073006900760065,0072006500740072007900440065006c00610079*/
} {
					orig := opts_1_box
					_ = orig
					clone := struct{
	force bool
	maxRetries int64
	recursive bool
	retryDelay int64
/*gopurs:record-v1:4:0066006f007200630065,006d006100780052006500740072006900650073,007200650063007500720073006900760065,0072006500740072007900440065006c00610079*/
}{}
					clone.force = (gopurs_runtime.RecordGet(orig, "force").IntVal) != (0)
					clone.maxRetries = gopurs_runtime.RecordGet(orig, "maxRetries").IntVal
					clone.recursive = (gopurs_runtime.RecordGet(orig, "recursive").IntVal) != (0)
					clone.retryDelay = gopurs_runtime.RecordGet(orig, "retryDelay").IntVal
					return clone
				}())
})
	})
	return cache_Node_FS_Sync_rm_prime_
}

var cache_Node_FS_Sync_rm gopurs_runtime.Value
var once_Node_FS_Sync_rm sync.Once
func Get_Node_FS_Sync_rm() gopurs_runtime.Value {
	once_Node_FS_Sync_rm.Do(func() {
		cache_Node_FS_Sync_rm = gopurs_runtime.Func(func(path_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_rm(path_0_box.StrVal())
})
	})
	return cache_Node_FS_Sync_rm
}

var cache_Node_FS_Sync_rename gopurs_runtime.Value
var once_Node_FS_Sync_rename sync.Once
func Get_Node_FS_Sync_rename() gopurs_runtime.Value {
	once_Node_FS_Sync_rename.Do(func() {
		cache_Node_FS_Sync_rename = gopurs_runtime.Func2(func(oldFile_0_box gopurs_runtime.Value, newFile_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_rename(oldFile_0_box.StrVal(), newFile_1_box.StrVal())
})
	})
	return cache_Node_FS_Sync_rename
}

var cache_Node_FS_Sync_realpath_prime_ gopurs_runtime.Value
var once_Node_FS_Sync_realpath_prime_ sync.Once
func Get_Node_FS_Sync_realpath_prime_() gopurs_runtime.Value {
	once_Node_FS_Sync_realpath_prime_.Do(func() {
		cache_Node_FS_Sync_realpath_prime_ = gopurs_runtime.Func2(func(path_0_box gopurs_runtime.Value, cache_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_realpath_prime_(path_0_box.StrVal(), cache_1_box)
})
	})
	return cache_Node_FS_Sync_realpath_prime_
}

var cache_Node_FS_Sync_realpath gopurs_runtime.Value
var once_Node_FS_Sync_realpath sync.Once
func Get_Node_FS_Sync_realpath() gopurs_runtime.Value {
	once_Node_FS_Sync_realpath.Do(func() {
		cache_Node_FS_Sync_realpath = gopurs_runtime.Func(func(path_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_realpath(path_0_box.StrVal())
})
	})
	return cache_Node_FS_Sync_realpath
}

var cache_Node_FS_Sync_readlink gopurs_runtime.Value
var once_Node_FS_Sync_readlink sync.Once
func Get_Node_FS_Sync_readlink() gopurs_runtime.Value {
	once_Node_FS_Sync_readlink.Do(func() {
		cache_Node_FS_Sync_readlink = gopurs_runtime.Func(func(path_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_readlink(path_0_box.StrVal())
})
	})
	return cache_Node_FS_Sync_readlink
}

var cache_Node_FS_Sync_readdir gopurs_runtime.Value
var once_Node_FS_Sync_readdir sync.Once
func Get_Node_FS_Sync_readdir() gopurs_runtime.Value {
	once_Node_FS_Sync_readdir.Do(func() {
		cache_Node_FS_Sync_readdir = gopurs_runtime.Func(func(file_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_readdir(file_0_box.StrVal())
})
	})
	return cache_Node_FS_Sync_readdir
}

var cache_Node_FS_Sync_readTextFile gopurs_runtime.Value
var once_Node_FS_Sync_readTextFile sync.Once
func Get_Node_FS_Sync_readTextFile() gopurs_runtime.Value {
	once_Node_FS_Sync_readTextFile.Do(func() {
		cache_Node_FS_Sync_readTextFile = gopurs_runtime.Func2(func(encoding_0_box gopurs_runtime.Value, file_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_readTextFile(uint32(encoding_0_box.IntVal), file_1_box.StrVal())
})
	})
	return cache_Node_FS_Sync_readTextFile
}

var cache_Node_FS_Sync_readFile gopurs_runtime.Value
var once_Node_FS_Sync_readFile sync.Once
func Get_Node_FS_Sync_readFile() gopurs_runtime.Value {
	once_Node_FS_Sync_readFile.Do(func() {
		cache_Node_FS_Sync_readFile = gopurs_runtime.Func(func(file_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_readFile(file_0_box.StrVal())
})
	})
	return cache_Node_FS_Sync_readFile
}

var cache_Node_FS_Sync_mkdtemp_prime_ gopurs_runtime.Value
var once_Node_FS_Sync_mkdtemp_prime_ sync.Once
func Get_Node_FS_Sync_mkdtemp_prime_() gopurs_runtime.Value {
	once_Node_FS_Sync_mkdtemp_prime_.Do(func() {
		cache_Node_FS_Sync_mkdtemp_prime_ = gopurs_runtime.Func2(func(prefix_0_box gopurs_runtime.Value, encoding_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_mkdtemp_prime_(prefix_0_box.StrVal(), uint32(encoding_1_box.IntVal))
})
	})
	return cache_Node_FS_Sync_mkdtemp_prime_
}

var cache_Node_FS_Sync_mkdtemp gopurs_runtime.Value
var once_Node_FS_Sync_mkdtemp sync.Once
func Get_Node_FS_Sync_mkdtemp() gopurs_runtime.Value {
	once_Node_FS_Sync_mkdtemp.Do(func() {
		cache_Node_FS_Sync_mkdtemp = gopurs_runtime.Func(func(prefix_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_mkdtemp(prefix_0_box.StrVal())
})
	})
	return cache_Node_FS_Sync_mkdtemp
}

var cache_Node_FS_Sync_mkdir_prime_ gopurs_runtime.Value
var once_Node_FS_Sync_mkdir_prime_ sync.Once
func Get_Node_FS_Sync_mkdir_prime_() gopurs_runtime.Value {
	once_Node_FS_Sync_mkdir_prime_.Do(func() {
		cache_Node_FS_Sync_mkdir_prime_ = gopurs_runtime.Func2(func(file_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_mkdir_prime_(file_0_box.StrVal(), func() struct{
	mode struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
}
	recursive bool
/*gopurs:record-v1:2:006d006f00640065,007200650063007500720073006900760065*/
} {
					orig := v_1_box
					_ = orig
					clone := struct{
	mode struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
}
	recursive bool
/*gopurs:record-v1:2:006d006f00640065,007200650063007500720073006900760065*/
}{}
					clone.mode = func() struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
} {
					orig := gopurs_runtime.RecordGet(orig, "mode")
					_ = orig
					clone := struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
}{}
					clone.g = func() struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
} {
					orig := gopurs_runtime.RecordGet(orig, "g")
					_ = orig
					clone := struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}{}
					clone.r = (gopurs_runtime.RecordGet(orig, "r").IntVal) != (0)
					clone.w = (gopurs_runtime.RecordGet(orig, "w").IntVal) != (0)
					clone.x = (gopurs_runtime.RecordGet(orig, "x").IntVal) != (0)
					return clone
				}()
					clone.o = func() struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
} {
					orig := gopurs_runtime.RecordGet(orig, "o")
					_ = orig
					clone := struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}{}
					clone.r = (gopurs_runtime.RecordGet(orig, "r").IntVal) != (0)
					clone.w = (gopurs_runtime.RecordGet(orig, "w").IntVal) != (0)
					clone.x = (gopurs_runtime.RecordGet(orig, "x").IntVal) != (0)
					return clone
				}()
					clone.u = func() struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
} {
					orig := gopurs_runtime.RecordGet(orig, "u")
					_ = orig
					clone := struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}{}
					clone.r = (gopurs_runtime.RecordGet(orig, "r").IntVal) != (0)
					clone.w = (gopurs_runtime.RecordGet(orig, "w").IntVal) != (0)
					clone.x = (gopurs_runtime.RecordGet(orig, "x").IntVal) != (0)
					return clone
				}()
					return clone
				}()
					clone.recursive = (gopurs_runtime.RecordGet(orig, "recursive").IntVal) != (0)
					return clone
				}())
})
	})
	return cache_Node_FS_Sync_mkdir_prime_
}

var cache_Node_FS_Sync_mkdir gopurs_runtime.Value
var once_Node_FS_Sync_mkdir sync.Once
func Get_Node_FS_Sync_mkdir() gopurs_runtime.Value {
	once_Node_FS_Sync_mkdir.Do(func() {
		cache_Node_FS_Sync_mkdir = gopurs_runtime.Func(func(path_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_mkdir(path_0_box.StrVal())
})
	})
	return cache_Node_FS_Sync_mkdir
}

var cache_Node_FS_Sync_lstat gopurs_runtime.Value
var once_Node_FS_Sync_lstat sync.Once
func Get_Node_FS_Sync_lstat() gopurs_runtime.Value {
	once_Node_FS_Sync_lstat.Do(func() {
		cache_Node_FS_Sync_lstat = gopurs_runtime.Func(func(file_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_lstat(file_0_box.StrVal())
})
	})
	return cache_Node_FS_Sync_lstat
}

var cache_Node_FS_Sync_link gopurs_runtime.Value
var once_Node_FS_Sync_link sync.Once
func Get_Node_FS_Sync_link() gopurs_runtime.Value {
	once_Node_FS_Sync_link.Do(func() {
		cache_Node_FS_Sync_link = gopurs_runtime.Func2(func(src_0_box gopurs_runtime.Value, dst_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_link(src_0_box.StrVal(), dst_1_box.StrVal())
})
	})
	return cache_Node_FS_Sync_link
}

var cache_Node_FS_Sync_fdWrite gopurs_runtime.Value
var once_Node_FS_Sync_fdWrite sync.Once
func Get_Node_FS_Sync_fdWrite() gopurs_runtime.Value {
	once_Node_FS_Sync_fdWrite.Do(func() {
		cache_Node_FS_Sync_fdWrite = gopurs_runtime.Func5(func(fd_0_box gopurs_runtime.Value, buff_1_box gopurs_runtime.Value, off_2_box gopurs_runtime.Value, len_3_box gopurs_runtime.Value, pos_4_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_fdWrite(fd_0_box, buff_1_box, off_2_box.IntVal, len_3_box.IntVal, Rebox_Node_FS_Sync_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](pos_4_box)))
})
	})
	return cache_Node_FS_Sync_fdWrite
}

var cache_Node_FS_Sync_fdRead gopurs_runtime.Value
var once_Node_FS_Sync_fdRead sync.Once
func Get_Node_FS_Sync_fdRead() gopurs_runtime.Value {
	once_Node_FS_Sync_fdRead.Do(func() {
		cache_Node_FS_Sync_fdRead = gopurs_runtime.Func5(func(fd_0_box gopurs_runtime.Value, buff_1_box gopurs_runtime.Value, off_2_box gopurs_runtime.Value, len_3_box gopurs_runtime.Value, pos_4_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_fdRead(fd_0_box, buff_1_box, off_2_box.IntVal, len_3_box.IntVal, Rebox_Node_FS_Sync_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](pos_4_box)))
})
	})
	return cache_Node_FS_Sync_fdRead
}

var cache_Node_FS_Sync_fdOpen gopurs_runtime.Value
var once_Node_FS_Sync_fdOpen sync.Once
func Get_Node_FS_Sync_fdOpen() gopurs_runtime.Value {
	once_Node_FS_Sync_fdOpen.Do(func() {
		cache_Node_FS_Sync_fdOpen = gopurs_runtime.Func3(func(file_0_box gopurs_runtime.Value, flags_1_box gopurs_runtime.Value, mode_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_fdOpen(file_0_box.StrVal(), uint32(flags_1_box.IntVal), Rebox_Node_FS_Sync_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](mode_2_box)))
})
	})
	return cache_Node_FS_Sync_fdOpen
}

var cache_Node_FS_Sync_fdNext gopurs_runtime.Value
var once_Node_FS_Sync_fdNext sync.Once
func Get_Node_FS_Sync_fdNext() gopurs_runtime.Value {
	once_Node_FS_Sync_fdNext.Do(func() {
		cache_Node_FS_Sync_fdNext = gopurs_runtime.Func2(func(fd_0_box gopurs_runtime.Value, buff_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_fdNext(fd_0_box, buff_1_box)
})
	})
	return cache_Node_FS_Sync_fdNext
}

var cache_Node_FS_Sync_fdFlush gopurs_runtime.Value
var once_Node_FS_Sync_fdFlush sync.Once
func Get_Node_FS_Sync_fdFlush() gopurs_runtime.Value {
	once_Node_FS_Sync_fdFlush.Do(func() {
		cache_Node_FS_Sync_fdFlush = gopurs_runtime.Func(func(fd_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_fdFlush(fd_0_box)
})
	})
	return cache_Node_FS_Sync_fdFlush
}

var cache_Node_FS_Sync_fdClose gopurs_runtime.Value
var once_Node_FS_Sync_fdClose sync.Once
func Get_Node_FS_Sync_fdClose() gopurs_runtime.Value {
	once_Node_FS_Sync_fdClose.Do(func() {
		cache_Node_FS_Sync_fdClose = gopurs_runtime.Func(func(fd_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_fdClose(fd_0_box)
})
	})
	return cache_Node_FS_Sync_fdClose
}

var cache_Node_FS_Sync_fdAppend gopurs_runtime.Value
var once_Node_FS_Sync_fdAppend sync.Once
func Get_Node_FS_Sync_fdAppend() gopurs_runtime.Value {
	once_Node_FS_Sync_fdAppend.Do(func() {
		cache_Node_FS_Sync_fdAppend = gopurs_runtime.Func2(func(fd_0_box gopurs_runtime.Value, buff_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_fdAppend(fd_0_box, buff_1_box)
})
	})
	return cache_Node_FS_Sync_fdAppend
}

var cache_Node_FS_Sync_exists gopurs_runtime.Value
var once_Node_FS_Sync_exists sync.Once
func Get_Node_FS_Sync_exists() gopurs_runtime.Value {
	once_Node_FS_Sync_exists.Do(func() {
		cache_Node_FS_Sync_exists = gopurs_runtime.Func(func(file_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_exists(file_0_box.StrVal())
})
	})
	return cache_Node_FS_Sync_exists
}

var cache_Node_FS_Sync_copyFile_prime_ gopurs_runtime.Value
var once_Node_FS_Sync_copyFile_prime_ sync.Once
func Get_Node_FS_Sync_copyFile_prime_() gopurs_runtime.Value {
	once_Node_FS_Sync_copyFile_prime_.Do(func() {
		cache_Node_FS_Sync_copyFile_prime_ = gopurs_runtime.Func3(func(src_0_box gopurs_runtime.Value, dest_1_box gopurs_runtime.Value, mode_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_copyFile_prime_(src_0_box.StrVal(), dest_1_box.StrVal(), mode_2_box)
})
	})
	return cache_Node_FS_Sync_copyFile_prime_
}

var cache_Node_FS_Sync_copyFile gopurs_runtime.Value
var once_Node_FS_Sync_copyFile sync.Once
func Get_Node_FS_Sync_copyFile() gopurs_runtime.Value {
	once_Node_FS_Sync_copyFile.Do(func() {
		cache_Node_FS_Sync_copyFile = gopurs_runtime.Func2(func(src_0_box gopurs_runtime.Value, dest_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_copyFile(src_0_box.StrVal(), dest_1_box.StrVal())
})
	})
	return cache_Node_FS_Sync_copyFile
}

var cache_Node_FS_Sync_chown gopurs_runtime.Value
var once_Node_FS_Sync_chown sync.Once
func Get_Node_FS_Sync_chown() gopurs_runtime.Value {
	once_Node_FS_Sync_chown.Do(func() {
		cache_Node_FS_Sync_chown = gopurs_runtime.Func3(func(file_0_box gopurs_runtime.Value, uid_1_box gopurs_runtime.Value, gid_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_chown(file_0_box.StrVal(), uid_1_box.IntVal, gid_2_box.IntVal)
})
	})
	return cache_Node_FS_Sync_chown
}

var cache_Node_FS_Sync_chmod gopurs_runtime.Value
var once_Node_FS_Sync_chmod sync.Once
func Get_Node_FS_Sync_chmod() gopurs_runtime.Value {
	once_Node_FS_Sync_chmod.Do(func() {
		cache_Node_FS_Sync_chmod = gopurs_runtime.Func2(func(file_0_box gopurs_runtime.Value, perms_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_chmod(file_0_box.StrVal(), func() struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
} {
					orig := perms_1_box
					_ = orig
					clone := struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
}{}
					clone.g = func() struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
} {
					orig := gopurs_runtime.RecordGet(orig, "g")
					_ = orig
					clone := struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}{}
					clone.r = (gopurs_runtime.RecordGet(orig, "r").IntVal) != (0)
					clone.w = (gopurs_runtime.RecordGet(orig, "w").IntVal) != (0)
					clone.x = (gopurs_runtime.RecordGet(orig, "x").IntVal) != (0)
					return clone
				}()
					clone.o = func() struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
} {
					orig := gopurs_runtime.RecordGet(orig, "o")
					_ = orig
					clone := struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}{}
					clone.r = (gopurs_runtime.RecordGet(orig, "r").IntVal) != (0)
					clone.w = (gopurs_runtime.RecordGet(orig, "w").IntVal) != (0)
					clone.x = (gopurs_runtime.RecordGet(orig, "x").IntVal) != (0)
					return clone
				}()
					clone.u = func() struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
} {
					orig := gopurs_runtime.RecordGet(orig, "u")
					_ = orig
					clone := struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}{}
					clone.r = (gopurs_runtime.RecordGet(orig, "r").IntVal) != (0)
					clone.w = (gopurs_runtime.RecordGet(orig, "w").IntVal) != (0)
					clone.x = (gopurs_runtime.RecordGet(orig, "x").IntVal) != (0)
					return clone
				}()
					return clone
				}())
})
	})
	return cache_Node_FS_Sync_chmod
}

var cache_Node_FS_Sync_appendTextFile gopurs_runtime.Value
var once_Node_FS_Sync_appendTextFile sync.Once
func Get_Node_FS_Sync_appendTextFile() gopurs_runtime.Value {
	once_Node_FS_Sync_appendTextFile.Do(func() {
		cache_Node_FS_Sync_appendTextFile = gopurs_runtime.Func3(func(encoding_0_box gopurs_runtime.Value, file_1_box gopurs_runtime.Value, buff_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_appendTextFile(uint32(encoding_0_box.IntVal), file_1_box.StrVal(), buff_2_box.StrVal())
})
	})
	return cache_Node_FS_Sync_appendTextFile
}

var cache_Node_FS_Sync_appendFile gopurs_runtime.Value
var once_Node_FS_Sync_appendFile sync.Once
func Get_Node_FS_Sync_appendFile() gopurs_runtime.Value {
	once_Node_FS_Sync_appendFile.Do(func() {
		cache_Node_FS_Sync_appendFile = gopurs_runtime.Func2(func(file_0_box gopurs_runtime.Value, buff_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_appendFile(file_0_box.StrVal(), buff_1_box)
})
	})
	return cache_Node_FS_Sync_appendFile
}

var cache_Node_FS_Sync_access_prime_ gopurs_runtime.Value
var once_Node_FS_Sync_access_prime_ sync.Once
func Get_Node_FS_Sync_access_prime_() gopurs_runtime.Value {
	once_Node_FS_Sync_access_prime_.Do(func() {
		cache_Node_FS_Sync_access_prime_ = gopurs_runtime.Func2(func(path_0_box gopurs_runtime.Value, mode_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Sync_access_prime_(path_0_box.StrVal(), mode_1_box)
})
	})
	return cache_Node_FS_Sync_access_prime_
}

var cache_Node_FS_Sync_access gopurs_runtime.Value
var once_Node_FS_Sync_access sync.Once
func Get_Node_FS_Sync_access() gopurs_runtime.Value {
	once_Node_FS_Sync_access.Do(func() {
		cache_Node_FS_Sync_access = gopurs_runtime.Apply2(Get_Data_Function_flip__245216652(), Get_Node_FS_Sync_access_prime_(), Get_Node_FS_Constants_f_OK())
	})
	return cache_Node_FS_Sync_access
}

func Call_Node_FS_Sync_writeTextFile(encoding_0 uint32, file_1 string, text_2 string) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (encoding_0 == 2598402200) {
__t0 = gopurs_runtime.StrWithCodeUnits("ASCII", 5)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 346813718) {
__t0 = gopurs_runtime.StrWithCodeUnits("UTF8", 4)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 2352678688) {
__t0 = gopurs_runtime.StrWithCodeUnits("UTF16LE", 7)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 4287456318) {
__t0 = gopurs_runtime.StrWithCodeUnits("UCS2", 4)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 2405785054) {
__t0 = gopurs_runtime.StrWithCodeUnits("Base64", 6)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 2476550165) {
__t0 = gopurs_runtime.StrWithCodeUnits("Base64Url", 9)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 3576003686) {
__t0 = gopurs_runtime.StrWithCodeUnits("Latin1", 6)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 349879974) {
__t0 = gopurs_runtime.StrWithCodeUnits("Binary", 6)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 106823740) {
__t0 = gopurs_runtime.StrWithCodeUnits("Hex", 3)
goto end_branch_0
} else {

}
}
{
__t0 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_0:
return gopurs_runtime.UncurriedApp3(Get_Node_FS_Sync_writeFileSyncImpl(), gopurs_runtime.Str(file_1), gopurs_runtime.Str(text_2), gopurs_runtime.RecordShape1(GopursRecordKeys_4e6f64655f46535f53796e63_0, __t0))
})
}

func Call_Node_FS_Sync_writeFile(file_0 string, buff_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp3(Get_Node_FS_Sync_writeFileSyncImpl(), gopurs_runtime.Str(file_0), buff_1, gopurs_runtime.RecordDict0())
})
}

func Call_Node_FS_Sync_utimes(file_0 string, atime_1 *Constructor_Data_DateTime_DateTime, mtime_2 *Constructor_Data_DateTime_DateTime) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): toEpochMilliseconds__3082194310_3_0 shape=App(Var) bindingType=(Func [(ADT ["Data","DateTime","DateTime"] [])] Number)
toEpochMilliseconds__3082194310_3_0 := gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_DateTime_Instant_unInstant(), Get_Data_DateTime_Instant_fromDateTime())
_ = toEpochMilliseconds__3082194310_3_0
// TAST (Let): __local_var_4_1 shape=Other bindingType=Int
__local_var_4_1 := gopurs_runtime.IntDivPos64(gopurs_runtime.Apply(Get_Data_Int_round(), gopurs_runtime.Float(gopurs_runtime.Apply(toEpochMilliseconds__3082194310_3_0, gopurs_runtime.Value{Type: 9, IntVal: 1665554298, UnsafePtr: unsafe.Pointer(atime_1)}).FloatVal())).IntVal, int64(1000))
_ = __local_var_4_1
// TAST (Let): __local_var_5_2 shape=Other bindingType=Int
__local_var_5_2 := gopurs_runtime.IntDivPos64(gopurs_runtime.Apply(Get_Data_Int_round(), gopurs_runtime.Float(gopurs_runtime.Apply(toEpochMilliseconds__3082194310_3_0, gopurs_runtime.Value{Type: 9, IntVal: 1665554298, UnsafePtr: unsafe.Pointer(mtime_2)}).FloatVal())).IntVal, int64(1000))
_ = __local_var_5_2
return gopurs_runtime.UncurriedApp3(Get_Node_FS_Sync_utimesSyncImpl(), gopurs_runtime.Str(file_0), gopurs_runtime.Int(__local_var_4_1), gopurs_runtime.Int(__local_var_5_2))
})
}

func Call_Node_FS_Sync_unlink(file_0 string) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp(Get_Node_FS_Sync_unlinkSyncImpl(), gopurs_runtime.Str(file_0))
})
}

func Call_Node_FS_Sync_truncate(file_0 string, len_1 int64) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp2(Get_Node_FS_Sync_truncateSyncImpl(), gopurs_runtime.Str(file_0), gopurs_runtime.Int(len_1))
})
}

func Call_Node_FS_Sync_symlink(src_0 string, dst_1 string, ty_2 uint32) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
var __t1 string
{
if (ty_2 == 412807545) {
__t1 = "file"
goto end_branch_1
} else {

}
}
{
if (ty_2 == 1233639648) {
__t1 = "dir"
goto end_branch_1
} else {

}
}
{
if (ty_2 == 2452691345) {
__t1 = "junction"
goto end_branch_1
} else {

}
}
{
__t1 = func() gopurs_runtime.Value { panic("Failed pattern match") }().StrVal()
}
end_branch_1:
// TAST (Let): __local_var_3_0 shape=Branch(LitString, LitString, LitString, def=Other) bindingType=Any
__local_var_3_0 := __t1
_ = __local_var_3_0
return gopurs_runtime.UncurriedApp3(Get_Node_FS_Sync_symlinkSyncImpl(), gopurs_runtime.Str(src_0), gopurs_runtime.Str(dst_1), gopurs_runtime.Str(__local_var_3_0))
})
}

func Call_Node_FS_Sync_stat(file_0 string) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp(Get_Node_FS_Sync_statSyncImpl(), gopurs_runtime.Str(file_0))
})
}

func Call_Node_FS_Sync_rmdir_prime_(path_0 string, opts_1 struct{
	maxRetries int64
	retryDelay int64
/*gopurs:record-v1:2:006d006100780052006500740072006900650073,0072006500740072007900440065006c00610079*/
}) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp2(Get_Node_FS_Sync_rmdirSyncImpl(), gopurs_runtime.Str(path_0), func() gopurs_runtime.Value {
				orig := opts_1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_4e6f64655f46535f53796e63_1, gopurs_runtime.Int(orig.maxRetries), gopurs_runtime.Int(orig.retryDelay))
				}())
})
}

func Call_Node_FS_Sync_rmdir(path_0 string) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp2(Get_Node_FS_Sync_rmdirSyncImpl(), gopurs_runtime.Str(path_0), gopurs_runtime.RecordShape2(GopursRecordKeys_4e6f64655f46535f53796e63_1, gopurs_runtime.Int(int64(0)), gopurs_runtime.Int(int64(100))))
})
}

func Call_Node_FS_Sync_rm_prime_(path_0 string, opts_1 struct{
	force bool
	maxRetries int64
	recursive bool
	retryDelay int64
/*gopurs:record-v1:4:0066006f007200630065,006d006100780052006500740072006900650073,007200650063007500720073006900760065,0072006500740072007900440065006c00610079*/
}) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp2(Get_Node_FS_Sync_rmSyncImpl(), gopurs_runtime.Str(path_0), func() gopurs_runtime.Value {
				orig := opts_1
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_4e6f64655f46535f53796e63_2, gopurs_runtime.Bool(orig.force), gopurs_runtime.Int(orig.maxRetries), gopurs_runtime.Bool(orig.recursive), gopurs_runtime.Int(orig.retryDelay))
				}())
})
}

func Call_Node_FS_Sync_rm(path_0 string) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp2(Get_Node_FS_Sync_rmSyncImpl(), gopurs_runtime.Str(path_0), gopurs_runtime.RecordShape4(GopursRecordKeys_4e6f64655f46535f53796e63_2, gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(100)), gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(1000))))
})
}

func Call_Node_FS_Sync_rename(oldFile_0 string, newFile_1 string) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp2(Get_Node_FS_Sync_renameSyncImpl(), gopurs_runtime.Str(oldFile_0), gopurs_runtime.Str(newFile_1))
})
}

func Call_Node_FS_Sync_realpath_prime_(path_0 string, cache_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp2(Get_Node_FS_Sync_realpathSyncImpl(), gopurs_runtime.Str(path_0), cache_1)
})
}

func Call_Node_FS_Sync_realpath(path_0 string) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp2(Get_Node_FS_Sync_realpathSyncImpl(), gopurs_runtime.Str(path_0), gopurs_runtime.RecordDict0())
})
}

func Call_Node_FS_Sync_readlink(path_0 string) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp(Get_Node_FS_Sync_readlinkSyncImpl(), gopurs_runtime.Str(path_0))
})
}

func Call_Node_FS_Sync_readdir(file_0 string) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp(Get_Node_FS_Sync_readdirSyncImpl(), gopurs_runtime.Str(file_0))
})
}

func Call_Node_FS_Sync_readTextFile(encoding_0 uint32, file_1 string) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (encoding_0 == 2598402200) {
__t0 = gopurs_runtime.StrWithCodeUnits("ASCII", 5)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 346813718) {
__t0 = gopurs_runtime.StrWithCodeUnits("UTF8", 4)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 2352678688) {
__t0 = gopurs_runtime.StrWithCodeUnits("UTF16LE", 7)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 4287456318) {
__t0 = gopurs_runtime.StrWithCodeUnits("UCS2", 4)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 2405785054) {
__t0 = gopurs_runtime.StrWithCodeUnits("Base64", 6)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 2476550165) {
__t0 = gopurs_runtime.StrWithCodeUnits("Base64Url", 9)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 3576003686) {
__t0 = gopurs_runtime.StrWithCodeUnits("Latin1", 6)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 349879974) {
__t0 = gopurs_runtime.StrWithCodeUnits("Binary", 6)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 106823740) {
__t0 = gopurs_runtime.StrWithCodeUnits("Hex", 3)
goto end_branch_0
} else {

}
}
{
__t0 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_0:
return gopurs_runtime.UncurriedApp2(Get_Node_FS_Sync_readFileSyncImpl(), gopurs_runtime.Str(file_1), gopurs_runtime.RecordShape1(GopursRecordKeys_4e6f64655f46535f53796e63_0, __t0))
})
}

func Call_Node_FS_Sync_readFile(file_0 string) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp2(Get_Node_FS_Sync_readFileSyncImpl(), gopurs_runtime.Str(file_0), gopurs_runtime.RecordDict0())
})
}

func Call_Node_FS_Sync_mkdtemp_prime_(prefix_0 string, encoding_1 uint32) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
var __t1 string
{
if (encoding_1 == 2598402200) {
__t1 = "ascii"
goto end_branch_1
} else {

}
}
{
if (encoding_1 == 346813718) {
__t1 = "utf8"
goto end_branch_1
} else {

}
}
{
if (encoding_1 == 2352678688) {
__t1 = "utf16le"
goto end_branch_1
} else {

}
}
{
if (encoding_1 == 4287456318) {
__t1 = "ucs2"
goto end_branch_1
} else {

}
}
{
if (encoding_1 == 2405785054) {
__t1 = "base64"
goto end_branch_1
} else {

}
}
{
if (encoding_1 == 2476550165) {
__t1 = "base64url"
goto end_branch_1
} else {

}
}
{
if (encoding_1 == 3576003686) {
__t1 = "latin1"
goto end_branch_1
} else {

}
}
{
if (encoding_1 == 349879974) {
__t1 = "binary"
goto end_branch_1
} else {

}
}
{
if (encoding_1 == 106823740) {
__t1 = "hex"
goto end_branch_1
} else {

}
}
{
__t1 = func() gopurs_runtime.Value { panic("Failed pattern match") }().StrVal()
}
end_branch_1:
// TAST (Let): __local_var_2_0 shape=Branch(LitString, LitString, LitString, LitString, LitString, LitString, LitString, LitString, LitString, def=Other) bindingType=Any
__local_var_2_0 := __t1
_ = __local_var_2_0
return gopurs_runtime.UncurriedApp2(Get_Node_FS_Sync_mkdtempImpl(), gopurs_runtime.Str(prefix_0), gopurs_runtime.Str(__local_var_2_0))
})
}

func Call_Node_FS_Sync_mkdtemp(prefix_0 string) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Get_Node_FS_Sync_mkdtemp_prime_(), gopurs_runtime.Str(prefix_0), gopurs_runtime.Value{Type: 9, IntVal: int64(346813718), UnsafePtr: nil})
}

func Call_Node_FS_Sync_mkdir_prime_(file_0 string, v_1 struct{
	mode struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
}
	recursive bool
/*gopurs:record-v1:2:006d006f00640065,007200650063007500720073006900760065*/
}) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_2_0 shape=Other bindingType=Any
__local_var_2_0 := v_1.mode
_ = __local_var_2_0
// TAST (Let): __local_var_3_1 shape=Other bindingType=Any
__local_var_3_1 := v_1.recursive
_ = __local_var_3_1
return gopurs_runtime.UncurriedApp2(Get_Node_FS_Sync_mkdirSyncImpl(), gopurs_runtime.Str(file_0), gopurs_runtime.RecordShape2(GopursRecordKeys_4e6f64655f46535f53796e63_3, gopurs_runtime.Str(Call_Node_FS_Perms_permsToString(__local_var_2_0)), gopurs_runtime.Bool(__local_var_3_1)))
})
}

func Call_Node_FS_Sync_mkdir(path_0 string) gopurs_runtime.Value {
__callback_fn_0 := Get_Node_FS_Sync_mkdir_prime_()
_ = __callback_fn_0
__callback_arg_1 := path_0
_ = __callback_arg_1
__callback_arg_2 := struct{
	mode struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
}
	recursive bool
/*gopurs:record-v1:2:006d006f00640065,007200650063007500720073006900760065*/
}{struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
}{func() struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
} {
					orig := func() gopurs_runtime.Value {
				orig := Rebox_Node_FS_Sync_2826095630_3689811023(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](Get_Node_FS_Perms_semiringPerm())).V2
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_4e6f64655f46535f53796e63_4, gopurs_runtime.Bool(orig.r), gopurs_runtime.Bool(orig.w), gopurs_runtime.Bool(orig.x))
				}()
					_ = orig
					clone := struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}{}
					clone.r = (gopurs_runtime.RecordGet(orig, "r").IntVal) != (0)
					clone.w = (gopurs_runtime.RecordGet(orig, "w").IntVal) != (0)
					clone.x = (gopurs_runtime.RecordGet(orig, "x").IntVal) != (0)
					return clone
				}(), func() struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
} {
					orig := func() gopurs_runtime.Value {
				orig := Rebox_Node_FS_Sync_2826095630_3689811023(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](Get_Node_FS_Perms_semiringPerm())).V2
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_4e6f64655f46535f53796e63_4, gopurs_runtime.Bool(orig.r), gopurs_runtime.Bool(orig.w), gopurs_runtime.Bool(orig.x))
				}()
					_ = orig
					clone := struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}{}
					clone.r = (gopurs_runtime.RecordGet(orig, "r").IntVal) != (0)
					clone.w = (gopurs_runtime.RecordGet(orig, "w").IntVal) != (0)
					clone.x = (gopurs_runtime.RecordGet(orig, "x").IntVal) != (0)
					return clone
				}(), func() struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
} {
					orig := func() gopurs_runtime.Value {
				orig := Rebox_Node_FS_Sync_2826095630_3689811023(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](Get_Node_FS_Perms_semiringPerm())).V2
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_4e6f64655f46535f53796e63_4, gopurs_runtime.Bool(orig.r), gopurs_runtime.Bool(orig.w), gopurs_runtime.Bool(orig.x))
				}()
					_ = orig
					clone := struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}{}
					clone.r = (gopurs_runtime.RecordGet(orig, "r").IntVal) != (0)
					clone.w = (gopurs_runtime.RecordGet(orig, "w").IntVal) != (0)
					clone.x = (gopurs_runtime.RecordGet(orig, "x").IntVal) != (0)
					return clone
				}()}, false}
_ = __callback_arg_2
return func(__native_callback func(string, struct{
	mode struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
}
	recursive bool
/*gopurs:record-v1:2:006d006f00640065,007200650063007500720073006900760065*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1, __callback_arg_2)
} else {

}
return gopurs_runtime.Apply2(__callback_fn_0, gopurs_runtime.Str(__callback_arg_1), func() gopurs_runtime.Value {
				orig := __callback_arg_2
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_4e6f64655f46535f53796e63_3, func() gopurs_runtime.Value {
				orig := orig.mode
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_4e6f64655f46535f53796e63_5, func() gopurs_runtime.Value {
				orig := orig.g
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_4e6f64655f46535f53796e63_4, gopurs_runtime.Bool(orig.r), gopurs_runtime.Bool(orig.w), gopurs_runtime.Bool(orig.x))
				}(), func() gopurs_runtime.Value {
				orig := orig.o
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_4e6f64655f46535f53796e63_4, gopurs_runtime.Bool(orig.r), gopurs_runtime.Bool(orig.w), gopurs_runtime.Bool(orig.x))
				}(), func() gopurs_runtime.Value {
				orig := orig.u
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_4e6f64655f46535f53796e63_4, gopurs_runtime.Bool(orig.r), gopurs_runtime.Bool(orig.w), gopurs_runtime.Bool(orig.x))
				}())
				}(), gopurs_runtime.Bool(orig.recursive))
				}())
}(gopurs_runtime.FunctionData[func(string, struct{
	mode struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
}
	recursive bool
/*gopurs:record-v1:2:006d006f00640065,007200650063007500720073006900760065*/
}) gopurs_runtime.Value](__callback_fn_0))
}

func Call_Node_FS_Sync_lstat(file_0 string) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp(Get_Node_FS_Sync_lstatSyncImpl(), gopurs_runtime.Str(file_0))
})
}

func Call_Node_FS_Sync_link(src_0 string, dst_1 string) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp2(Get_Node_FS_Sync_linkSyncImpl(), gopurs_runtime.Str(src_0), gopurs_runtime.Str(dst_1))
})
}

func Call_Node_FS_Sync_fdWrite(fd_0 gopurs_runtime.Value, buff_1 gopurs_runtime.Value, off_2 int64, len_3 int64, pos_4 *Constructor_Data_Maybe_Just[int64]) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
var __t1 gopurs_runtime.Value
{
if (pos_4 == nil) {
__t1 = Get_Data_Nullable_null()
goto end_branch_1
} else {

}
}
{
if (pos_4 != nil) {
__t1 = gopurs_runtime.Apply(Get_Data_Nullable_notNull(), gopurs_runtime.Int((pos_4).V0))
goto end_branch_1
} else {

}
}
{
__t1 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_1:
// TAST (Let): __local_var_5_0 shape=Branch(Var, App(Var), def=Other) bindingType=Any
__local_var_5_0 := __t1
_ = __local_var_5_0
return gopurs_runtime.UncurriedApp5(Get_Node_FS_Sync_writeSyncImpl(), fd_0, buff_1, gopurs_runtime.Int(off_2), gopurs_runtime.Int(len_3), __local_var_5_0)
})
}

func Call_Node_FS_Sync_fdRead(fd_0 gopurs_runtime.Value, buff_1 gopurs_runtime.Value, off_2 int64, len_3 int64, pos_4 *Constructor_Data_Maybe_Just[int64]) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
var __t1 gopurs_runtime.Value
{
if (pos_4 == nil) {
__t1 = Get_Data_Nullable_null()
goto end_branch_1
} else {

}
}
{
if (pos_4 != nil) {
__t1 = gopurs_runtime.Apply(Get_Data_Nullable_notNull(), gopurs_runtime.Int((pos_4).V0))
goto end_branch_1
} else {

}
}
{
__t1 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_1:
// TAST (Let): __local_var_5_0 shape=Branch(Var, App(Var), def=Other) bindingType=Any
__local_var_5_0 := __t1
_ = __local_var_5_0
return gopurs_runtime.UncurriedApp5(Get_Node_FS_Sync_readSyncImpl(), fd_0, buff_1, gopurs_runtime.Int(off_2), gopurs_runtime.Int(len_3), __local_var_5_0)
})
}

func Call_Node_FS_Sync_fdOpen(file_0 string, flags_1 uint32, mode_2 *Constructor_Data_Maybe_Just[int64]) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
var __t1 string
{
if (flags_1 == 1348558751) {
__t1 = "r"
goto end_branch_1
} else {

}
}
{
if (flags_1 == 1714907418) {
__t1 = "r+"
goto end_branch_1
} else {

}
}
{
if (flags_1 == 2592146220) {
__t1 = "rs"
goto end_branch_1
} else {

}
}
{
if (flags_1 == 133033993) {
__t1 = "rs+"
goto end_branch_1
} else {

}
}
{
if (flags_1 == 645393402) {
__t1 = "w"
goto end_branch_1
} else {

}
}
{
if (flags_1 == 3418597570) {
__t1 = "wx"
goto end_branch_1
} else {

}
}
{
if (flags_1 == 3059465279) {
__t1 = "w+"
goto end_branch_1
} else {

}
}
{
if (flags_1 == 1669790439) {
__t1 = "wx+"
goto end_branch_1
} else {

}
}
{
if (flags_1 == 2067342380) {
__t1 = "a"
goto end_branch_1
} else {

}
}
{
if (flags_1 == 60873492) {
__t1 = "ax"
goto end_branch_1
} else {

}
}
{
if (flags_1 == 1873877097) {
__t1 = "a+"
goto end_branch_1
} else {

}
}
{
if (flags_1 == 3487911729) {
__t1 = "ax+"
goto end_branch_1
} else {

}
}
{
__t1 = func() gopurs_runtime.Value { panic("Failed pattern match") }().StrVal()
}
end_branch_1:
// TAST (Let): __local_var_3_0 shape=Branch(LitString, LitString, LitString, LitString, LitString, LitString, LitString, LitString, LitString, LitString, LitString, LitString, def=Other) bindingType=Any
__local_var_3_0 := __t1
_ = __local_var_3_0
var __t3 gopurs_runtime.Value
{
if (mode_2 == nil) {
__t3 = Get_Data_Nullable_null()
goto end_branch_3
} else {

}
}
{
if (mode_2 != nil) {
__t3 = gopurs_runtime.Apply(Get_Data_Nullable_notNull(), gopurs_runtime.Int((mode_2).V0))
goto end_branch_3
} else {

}
}
{
__t3 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_3:
// TAST (Let): __local_var_4_2 shape=Branch(Var, App(Var), def=Other) bindingType=Any
__local_var_4_2 := __t3
_ = __local_var_4_2
return gopurs_runtime.UncurriedApp3(Get_Node_FS_Sync_openSyncImpl(), gopurs_runtime.Str(file_0), gopurs_runtime.Str(__local_var_3_0), __local_var_4_2)
})
}

func Call_Node_FS_Sync_fdNext(fd_0 gopurs_runtime.Value, buff_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_2_0 shape=App(Var) bindingType=Any
__local_var_2_0 := Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()), Get_Node_Buffer_Immutable_size(), gopurs_runtime.Apply(Get_Node_Buffer_unsafeFreeze(), buff_1))
_ = __local_var_2_0
__local_var_3_1 := gopurs_runtime.Apply(__local_var_2_0, gopurs_runtime.Value{})
_ = __local_var_3_1
return gopurs_runtime.Apply(Call_Node_FS_Sync_fdRead(fd_0, buff_1, int64(0), __local_var_3_1.IntVal, Rebox_Node_FS_Sync_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))), gopurs_runtime.Value{})
})
}

func Call_Node_FS_Sync_fdFlush(fd_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp(Get_Node_FS_Sync_fsyncSyncImpl(), fd_0)
})
}

func Call_Node_FS_Sync_fdClose(fd_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp(Get_Node_FS_Sync_closeSyncImpl(), fd_0)
})
}

func Call_Node_FS_Sync_fdAppend(fd_0 gopurs_runtime.Value, buff_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_2_0 shape=App(Var) bindingType=Any
__local_var_2_0 := Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()), Get_Node_Buffer_Immutable_size(), gopurs_runtime.Apply(Get_Node_Buffer_unsafeFreeze(), buff_1))
_ = __local_var_2_0
__local_var_3_1 := gopurs_runtime.Apply(__local_var_2_0, gopurs_runtime.Value{})
_ = __local_var_3_1
return gopurs_runtime.Apply(Call_Node_FS_Sync_fdWrite(fd_0, buff_1, int64(0), __local_var_3_1.IntVal, Rebox_Node_FS_Sync_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))), gopurs_runtime.Value{})
})
}

func Call_Node_FS_Sync_exists(file_0 string) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp(Get_Node_FS_Sync_existsSyncImpl(), gopurs_runtime.Str(file_0))
})
}

func Call_Node_FS_Sync_copyFile_prime_(src_0 string, dest_1 string, mode_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp3(Get_Node_FS_Sync_copyFileImpl(), gopurs_runtime.Str(src_0), gopurs_runtime.Str(dest_1), mode_2)
})
}

func Call_Node_FS_Sync_copyFile(src_0 string, dest_1 string) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp3(Get_Node_FS_Sync_copyFileImpl(), gopurs_runtime.Str(src_0), gopurs_runtime.Str(dest_1), Get_Node_FS_Constants_copyFile_EXCL())
})
}

func Call_Node_FS_Sync_chown(file_0 string, uid_1 int64, gid_2 int64) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp3(Get_Node_FS_Sync_chownSyncImpl(), gopurs_runtime.Str(file_0), gopurs_runtime.Int(uid_1), gopurs_runtime.Int(gid_2))
})
}

func Call_Node_FS_Sync_chmod(file_0 string, perms_1 struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
}) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_2_0 shape=App(Var) bindingType=Any
__local_var_2_0 := Call_Node_FS_Perms_permsToString(perms_1)
_ = __local_var_2_0
return gopurs_runtime.UncurriedApp2(Get_Node_FS_Sync_chmodSyncImpl(), gopurs_runtime.Str(file_0), gopurs_runtime.Str(__local_var_2_0))
})
}

func Call_Node_FS_Sync_appendTextFile(encoding_0 uint32, file_1 string, buff_2 string) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (encoding_0 == 2598402200) {
__t0 = gopurs_runtime.StrWithCodeUnits("ASCII", 5)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 346813718) {
__t0 = gopurs_runtime.StrWithCodeUnits("UTF8", 4)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 2352678688) {
__t0 = gopurs_runtime.StrWithCodeUnits("UTF16LE", 7)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 4287456318) {
__t0 = gopurs_runtime.StrWithCodeUnits("UCS2", 4)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 2405785054) {
__t0 = gopurs_runtime.StrWithCodeUnits("Base64", 6)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 2476550165) {
__t0 = gopurs_runtime.StrWithCodeUnits("Base64Url", 9)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 3576003686) {
__t0 = gopurs_runtime.StrWithCodeUnits("Latin1", 6)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 349879974) {
__t0 = gopurs_runtime.StrWithCodeUnits("Binary", 6)
goto end_branch_0
} else {

}
}
{
if (encoding_0 == 106823740) {
__t0 = gopurs_runtime.StrWithCodeUnits("Hex", 3)
goto end_branch_0
} else {

}
}
{
__t0 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_0:
return gopurs_runtime.UncurriedApp3(Get_Node_FS_Sync_appendFileSyncImpl(), gopurs_runtime.Str(file_1), gopurs_runtime.Str(buff_2), gopurs_runtime.RecordShape1(GopursRecordKeys_4e6f64655f46535f53796e63_0, __t0))
})
}

func Call_Node_FS_Sync_appendFile(file_0 string, buff_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp3(Get_Node_FS_Sync_appendFileSyncImpl(), gopurs_runtime.Str(file_0), buff_1, gopurs_runtime.RecordDict0())
})
}

func Call_Node_FS_Sync_access_prime_(path_0 string, mode_1 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()), Get_Data_Either_blush(), Call_Effect_Exception_try__4272725202(gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp2(Get_Node_FS_Sync_accessImpl(), gopurs_runtime.Str(path_0), mode_1)
})))
}

func Rebox_Node_FS_Sync_2826095630_3689811023(in *Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]) *Constructor_Data_Semiring_Semiring[struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Semiring_Semiring[struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}]{}
		out.V0 = in.V0
		out.V1 = in.V1
		out.V2 = func() struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
} {
					orig := in.V2
					_ = orig
					clone := struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}{}
					clone.r = (gopurs_runtime.RecordGet(orig, "r").IntVal) != (0)
					clone.w = (gopurs_runtime.RecordGet(orig, "w").IntVal) != (0)
					clone.x = (gopurs_runtime.RecordGet(orig, "x").IntVal) != (0)
					return clone
				}()
		out.V3 = func() struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
} {
					orig := in.V3
					_ = orig
					clone := struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}{}
					clone.r = (gopurs_runtime.RecordGet(orig, "r").IntVal) != (0)
					clone.w = (gopurs_runtime.RecordGet(orig, "w").IntVal) != (0)
					clone.x = (gopurs_runtime.RecordGet(orig, "x").IntVal) != (0)
					return clone
				}()
	return out
}

func Rebox_Node_FS_Sync_3094389156_1170268447(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[int64] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[int64]{}
		out.V0 = in.V0.IntVal
	return out
}

func Get_Node_FS_Sync_accessImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_AccessImpl
}

func Get_Node_FS_Sync_appendFileSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_AppendFileSyncImpl
}

func Get_Node_FS_Sync_chmodSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_ChmodSyncImpl
}

func Get_Node_FS_Sync_chownSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_ChownSyncImpl
}

func Get_Node_FS_Sync_closeSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_CloseSyncImpl
}

func Get_Node_FS_Sync_copyFileImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_CopyFileImpl
}

func Get_Node_FS_Sync_existsSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_ExistsSyncImpl
}

func Get_Node_FS_Sync_fsyncSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_FsyncSyncImpl
}

func Get_Node_FS_Sync_linkSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_LinkSyncImpl
}

func Get_Node_FS_Sync_lstatSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_LstatSyncImpl
}

func Get_Node_FS_Sync_mkdirSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_MkdirSyncImpl
}

func Get_Node_FS_Sync_mkdtempImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_MkdtempImpl
}

func Get_Node_FS_Sync_openSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_OpenSyncImpl
}

func Get_Node_FS_Sync_readFileSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_ReadFileSyncImpl
}

func Get_Node_FS_Sync_readSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_ReadSyncImpl
}

func Get_Node_FS_Sync_readdirSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_ReaddirSyncImpl
}

func Get_Node_FS_Sync_readlinkSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_ReadlinkSyncImpl
}

func Get_Node_FS_Sync_realpathSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_RealpathSyncImpl
}

func Get_Node_FS_Sync_renameSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_RenameSyncImpl
}

func Get_Node_FS_Sync_rmSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_RmSyncImpl
}

func Get_Node_FS_Sync_rmdirSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_RmdirSyncImpl
}

func Get_Node_FS_Sync_statSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_StatSyncImpl
}

func Get_Node_FS_Sync_symlinkSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_SymlinkSyncImpl
}

func Get_Node_FS_Sync_truncateSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_TruncateSyncImpl
}

func Get_Node_FS_Sync_unlinkSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_UnlinkSyncImpl
}

func Get_Node_FS_Sync_utimesSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_UtimesSyncImpl
}

func Get_Node_FS_Sync_writeFileSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_WriteFileSyncImpl
}

func Get_Node_FS_Sync_writeSyncImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Sync_WriteSyncImpl
}

var GopursRecordKeys_4e6f64655f46535f53796e63_0 = gopurs_runtime.InternRecordKeys1("encoding")

var GopursRecordKeys_4e6f64655f46535f53796e63_1 = gopurs_runtime.InternRecordKeys2("maxRetries", "retryDelay")

var GopursRecordKeys_4e6f64655f46535f53796e63_2 = gopurs_runtime.InternRecordKeys4("force", "maxRetries", "recursive", "retryDelay")

var GopursRecordKeys_4e6f64655f46535f53796e63_3 = gopurs_runtime.InternRecordKeys2("mode", "recursive")

var GopursRecordKeys_4e6f64655f46535f53796e63_4 = gopurs_runtime.InternRecordKeys3("r", "w", "x")

var GopursRecordKeys_4e6f64655f46535f53796e63_5 = gopurs_runtime.InternRecordKeys3("g", "o", "u")

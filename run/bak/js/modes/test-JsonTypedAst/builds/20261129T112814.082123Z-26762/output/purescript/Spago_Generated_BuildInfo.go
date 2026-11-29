package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Spago_Generated_BuildInfo_spagoVersion gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("0.93.45", 7)
func Get_Spago_Generated_BuildInfo_spagoVersion() gopurs_runtime.Value {
	return cache_Spago_Generated_BuildInfo_spagoVersion
}

var cache_Spago_Generated_BuildInfo_pursVersion gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("0.15.17", 7)
func Get_Spago_Generated_BuildInfo_pursVersion() gopurs_runtime.Value {
	return cache_Spago_Generated_BuildInfo_pursVersion
}

var cache_Spago_Generated_BuildInfo_packages gopurs_runtime.Value
var once_Spago_Generated_BuildInfo_packages sync.Once
func Get_Spago_Generated_BuildInfo_packages() gopurs_runtime.Value {
	once_Spago_Generated_BuildInfo_packages.Do(func() {
		cache_Spago_Generated_BuildInfo_packages = func() gopurs_runtime.Value {
				orig := struct{
	gopurs_field_106_115_111_110_45_100_105_97_103_110_111_115_116_105_99 string
/*gopurs:record-v1:1:006a0073006f006e002d0064006900610067006e006f0073007400690063*/
}{"0.0.0"}
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_537061676f5f47656e6572617465645f4275696c64496e666f_0, gopurs_runtime.Str(orig.gopurs_field_106_115_111_110_45_100_105_97_103_110_111_115_116_105_99))
				}()
	})
	return cache_Spago_Generated_BuildInfo_packages
}





var GopursRecordKeys_537061676f5f47656e6572617465645f4275696c64496e666f_0 = gopurs_runtime.InternRecordKeys1("json-diagnostic")

package seeds

import (
	"fmt"
	"reflect"
)

type Seeds struct{}

func SeedSingle(seederName string) {
	// 获取 seeds 包的反射值
	pkg := reflect.ValueOf(Seeds{})
	methodValue := pkg.MethodByName(seederName)
	if !methodValue.IsValid() {
		fmt.Printf("method %s not found\n", seederName)
		return
	}
	// 调用方法
	methodValue.Call(nil)
}

func SeedAll() {
	// 获取 seeds 包的反射值
	pkg := reflect.ValueOf(Seeds{})
	umMethods := pkg.NumMethod()
	for i := 0; i < umMethods; i++ {
		// 获取方法的反射值
		methodValue := reflect.ValueOf(Seeds{}).Method(i)
		// 调用方法
		methodValue.Call(nil)
	}
}

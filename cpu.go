package main

import (
    "fmt"
    "os"
    "strconv"
    "strings"
		"time"
)
func getCPU(line string) (int64,int64,error){
	cnt:=0
	newLine := strings.Split(line, "cpu")
	newLine[1] = strings.TrimLeft(newLine[1], " \t")
	var sum int64
	var sum2 int64
	num:=""
	for _,c:= range newLine[1]{
		if c==' '&&num!=""{
				value,err:= strconv.Atoi(num)
				if err!=nil{
					fmt.Println("checky: Conversion failed:", err)
					return 0,0,err
				}
				sum+=int64(value)
				if cnt==3||cnt==4 {
					sum2+=int64(value)
				}
				num=""
				cnt++
		}else{
			num+=string(c)
		}
	}
	value,err:= strconv.Atoi(num)
	if err!=nil{
		fmt.Println("checky: Conversion failed:", err)
		return 0,0, err
	} 
	sum+=int64(value)
	return sum,sum2,nil
}
func cpuInfo()(int64,int64,error){
    path := "/proc/stat"
    data, err := os.ReadFile(path)
    if err != nil {
        fmt.Println("checky: Error reading CPU info: ", err)
        return 0,0,err
    }
		lines:= strings.SplitN(string(data),"\n", 2)
		tot,idle, err:= getCPU(lines[0])
		if err!=nil{
			fmt.Println("checky: Error getting the cpu info")
			return 0,0,err
		}
		return tot,idle,nil
}
func getCPUUsage() (float32, error) {
	tot1, idle1, err := cpuInfo()
	if err != nil {
		return 0, err
	}

	time.Sleep(time.Second)

	tot2, idle2, err := cpuInfo()
	if err != nil {
		return 0, err
	}
	tot := tot2 - tot1
	idle := idle2 - idle1

	return float32(tot-idle) / float32(tot) * 100, nil
}

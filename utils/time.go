package utils

import "time"

var (
	LocUTC8, _      = time.LoadLocation("Asia/Shanghai") //(UTC+08:00) 北京,重庆,香港,乌鲁木齐
	LocUTC7, _      = time.LoadLocation("Asia/Bangkok")  //(UTC+07:00) 曼谷,河内,雅加达
	LocUSEastern, _ = time.LoadLocation("US/Eastern")    //(UTC-04:00) 大西洋时间（加拿大）
	LocUTC, _       = time.LoadLocation("UTC")           //(UTC+00:00) 协调世界时
)

var (
	//ae
	AeTimeFormat     = "2006-01-02T15:04:05+08:00"
	AeHourTimeFormat = "2006-01-02T15+08:00"
	//km
	KmTimeFormat = "2006-01-02T15:04:05+07:00"
	//ag
	AgTimeFormat = "2006-01-02 15:04:05"
	//cq9
	CQ9TimeFormat = time.RFC3339
	//dg
	DGTimeFormat = "2006-01-02 15:04:05"
	//evo
	EVOTimeFormat = "2006-01-02T15:04:05.410"
	//wm
	WmTimeFormat = "20060102150405"
	//ygr
	YgrTimeFormat = time.RFC3339
	//funky
	FunkyFormat = time.RFC3339
)

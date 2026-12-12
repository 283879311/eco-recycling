#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""修复三个 geo handler：e.OK/e.Error 依赖 MakeContext 填充的上下文，漏了会 nil panic。"""
import io
import sys

P = "/home/hp/go-admin/backend/app/biz/apis/community_api.go"
s = io.open(P, encoding="utf-8").read()

PAIRS = [
    ('''func (e AdminCommunityApi) GeoConfig(c *gin.Context) {
	tk := strings.TrimSpace(config.ExtConfig.Tianditu.BrowserKey)''',
     '''func (e AdminCommunityApi) GeoConfig(c *gin.Context) {
	if err := e.MakeContext(c).Errors; err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	tk := strings.TrimSpace(config.ExtConfig.Tianditu.BrowserKey)'''),
    ('''func (e AdminCommunityApi) GeoSearch(c *gin.Context) {
	keyword := strings.TrimSpace(c.Query("keyword"))''',
     '''func (e AdminCommunityApi) GeoSearch(c *gin.Context) {
	if err := e.MakeContext(c).Errors; err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	keyword := strings.TrimSpace(c.Query("keyword"))'''),
    ('''func (e AdminCommunityApi) GeoReverse(c *gin.Context) {
	lng, err1 := strconv.ParseFloat(c.Query("lng"), 64)''',
     '''func (e AdminCommunityApi) GeoReverse(c *gin.Context) {
	if err := e.MakeContext(c).Errors; err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	lng, err1 := strconv.ParseFloat(c.Query("lng"), 64)'''),
]

for old, new in PAIRS:
    if s.count(old) != 1:
        print("FAIL 片段出现 %d 次：%s" % (s.count(old), old[:80]))
        sys.exit(1)
    s = s.replace(old, new)

io.open(P, "w", encoding="utf-8", newline="\n").write(s)
print("FIXED MakeContext")

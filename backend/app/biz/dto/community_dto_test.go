package dto

import "testing"

// TestNearbyStationReqParse 入参解析：文档口径 latitude/longitude 必填、
// distance 可选且缺省 5000 米，非法值必须报错而不是静默取默认值。
func TestNearbyStationReqParse(t *testing.T) {
	cases := []struct {
		name     string
		req      NearbyStationReq
		wantErr  bool
		wantDist float64
	}{
		{
			name:     "只有经纬度时距离取默认5000",
			req:      NearbyStationReq{Latitude: "30.92", Longitude: "121.47"},
			wantDist: NearbyDefaultDistance,
		},
		{
			name:     "显式距离",
			req:      NearbyStationReq{Latitude: "30.92", Longitude: "121.47", Distance: "1200"},
			wantDist: 1200,
		},
		{name: "缺纬度", req: NearbyStationReq{Longitude: "121.47"}, wantErr: true},
		{name: "缺经度", req: NearbyStationReq{Latitude: "30.92"}, wantErr: true},
		{name: "纬度不是数字", req: NearbyStationReq{Latitude: "abc", Longitude: "121.47"}, wantErr: true},
		{name: "纬度越界", req: NearbyStationReq{Latitude: "91", Longitude: "121.47"}, wantErr: true},
		{name: "经度越界", req: NearbyStationReq{Latitude: "30.92", Longitude: "181"}, wantErr: true},
		{name: "距离不是数字", req: NearbyStationReq{Latitude: "30.92", Longitude: "121.47", Distance: "x"}, wantErr: true},
		{name: "距离为0", req: NearbyStationReq{Latitude: "30.92", Longitude: "121.47", Distance: "0"}, wantErr: true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			lat, lng, dist, err := c.req.Parse()
			if c.wantErr {
				if err == nil {
					t.Fatalf("期望报错，实际通过：lat=%v lng=%v dist=%v", lat, lng, dist)
				}
				return
			}
			if err != nil {
				t.Fatalf("解析失败：%v", err)
			}
			if dist != c.wantDist {
				t.Fatalf("距离 = %v，期望 %v", dist, c.wantDist)
			}
		})
	}
}

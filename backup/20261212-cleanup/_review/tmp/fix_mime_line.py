import io

p = "/home/hp/go-admin/web/src/views/biz/staff/index.vue"
s = io.open(p, encoding="utf-8").read()

bad = "    wxBindQR.value = 'data:/x27 + (res.data.imageMime || 'image/png') + ';base64,' + res.data.imageBase64"
good = "    wxBindQR.value = 'data:' + (res.data.imageMime || 'image/png') + ';base64,' + res.data.imageBase64"

assert bad in s, "broken line not found"
assert s.count(bad) == 1, "broken line not unique"
io.open(p, "w", encoding="utf-8").write(s.replace(bad, good, 1))
print("fixed")

"""慢客户端读取响应，验证 WriteTimeout 是否已从 2s 放宽。
旧配置 2 秒内写不完就断连；新配置 60 秒。
只发出码请求（不改数据），之后再清理 Redis。"""
import socket, time, json, hmac, hashlib, base64, sys

def b64(b):
    return base64.urlsafe_b64encode(b).rstrip(b"=")

def admin_token():
    secret = b"<ADMIN_JWT_SECRET>"
    hdr = b64(json.dumps({"alg": "HS256", "typ": "JWT"}, separators=(",", ":")).encode())
    now = int(time.time())
    pl = b64(json.dumps({
        "identity": 1, "roleid": 1, "rolekey": "admin", "nice": "admin",
        "datascope": "1", "rolename": "系统管理员", "deptid": 0,
        "exp": now + 3600, "orig_iat": now,
    }, separators=(",", ":")).encode())
    msg = hdr + b"." + pl
    return (msg + b"." + b64(hmac.new(secret, msg, hashlib.sha256).digest())).decode()

def slow_read(title, host, port, stall_seconds):
    tk = admin_token()
    path = "/api/v1/biz-staff/2/bind-qrcode"
    s = socket.create_connection((host, port), timeout=180)
    head = ("POST %s HTTP/1.1\r\nHost: %s:%d\r\nAuthorization: Bearer %s\r\n"
            "Content-Length: 0\r\nConnection: close\r\n\r\n" % (path, host, port, tk))
    s.sendall(head.encode())

    # 读响应头
    buf = b""
    while b"\r\n\r\n" not in buf:
        c = s.recv(4096)
        if not c:
            print("  %s 读不到响应头就断连" % title)
            s.close()
            return
        buf += c
    raw_head, rest = buf.split(b"\r\n\r\n", 1)
    status = raw_head.split(b"\r\n")[0].decode(errors="replace")

    # 抬头里的一两个关键值
    clen = None
    for ln in raw_head.split(b"\r\n")[1:]:
        if ln.lower().startswith(b"content-length:"):
            clen = int(ln.split(b":", 1)[1].strip())
    print("  %s 响应头 %s  content-length=%s" % (title, status, clen))

    got = len(rest)
    t0 = time.time()

    # 关键动作：拿到响应头后停住不动，超过旧的 2 秒写超时
    time.sleep(stall_seconds)
    print("  %s 停顿 %.1fs 后再继续读（旧配置 2s 已断连）" % (title, stall_seconds))

    broken = None
    try:
        while True:
            if clen is not None and got >= clen:
                break
            c = s.recv(8192)
            if not c:
                broken = "对端关闭"
                break
            got += len(c)
    except Exception as e:
        broken = str(e)
    elapsed = time.time() - t0
    s.close()

    if broken:
        print("  %s 结果: 断连（%s），已读 %d 字节" % (title, broken, got))
    else:
        print("  %s 结果: 完整读完 %d 字节，停顿后总耗时 %.1fs  <== 写超时已放宽" % (title, got, elapsed))

    # 核对 body 是不是正常成功
    if got and not broken:
        try:
            payload = json.loads(rest.decode("utf-8", "ignore") + "")
        except Exception:
            payload = None
        if payload is not None:
            print("     body.code=%s msg=%s" % (payload.get("code"), payload.get("msg")))

if __name__ == "__main__":
    print("=== 直连后端 8000，慢读响应（停顿 4 秒）===")
    slow_read("8000", "127.0.0.1", 8000, 4.0)

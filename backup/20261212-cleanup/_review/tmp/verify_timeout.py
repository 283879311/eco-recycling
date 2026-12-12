"""验证 readtimeout/writertimeout 与代理 keep-alive 修复是否生效。只发 GET 与出码，不改数据。"""
import socket, time, json, hmac, hashlib, base64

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

def request(sock, method, path, host, token=None):
    body = b""
    head = "%s %s HTTP/1.1\r\nHost: %s\r\nConnection: keep-alive\r\nContent-Length: 0\r\n" % (method, path, host)
    if token:
        head += "Authorization: Bearer %s\r\n" % token
    sock.sendall((head + "\r\n").encode())

    buf = b""
    while b"\r\n\r\n" not in buf:
        chunk = sock.recv(65536)
        if not chunk:
            return None, b""
        buf += chunk
    raw_head, rest = buf.split(b"\r\n\r\n", 1)
    lines = raw_head.split(b"\r\n")
    status = lines[0].decode(errors="replace")

    clen = None
    chunked = False
    for ln in lines[1:]:
        low = ln.lower()
        if low.startswith(b"content-length:"):
            clen = int(ln.split(b":", 1)[1].strip())
        elif low.startswith(b"transfer-encoding:") and b"chunked" in low:
            chunked = True

    if chunked:
        while not rest.endswith(b"0\r\n\r\n"):
            chunk = sock.recv(65536)
            if not chunk:
                break
            rest += chunk
    elif clen is not None:
        while len(rest) < clen:
            chunk = sock.recv(65536)
            if not chunk:
                break
            rest += chunk
    return status, rest

def reuse_test(label, port, idle, path, host):
    """建连接 -> 请求 -> 空闲 idle 秒 -> 同一连接再请求。"""
    try:
        s = socket.create_connection(("127.0.0.1", port), timeout=10)
    except Exception as e:
        print("  %-24s 建连失败 %s" % (label, e))
        return
    st1, _ = request(s, "GET", path, host)
    print("  %-24s 第1次 %s" % (label, st1))
    time.sleep(idle)
    try:
        st2, _ = request(s, "GET", path, host)
        if st2 is None:
            print("  %-24s 空闲 %ds 后 连接已被关闭（第2次无响应）" % (label, idle))
        else:
            print("  %-24s 空闲 %ds 后 第2次 %s  <- 复用成功" % (label, idle, st2))
    except Exception as e:
        print("  %-24s 空闲 %ds 后 复用失败: %s" % (label, idle, e))
    finally:
        s.close()

def redis_clear():
    class R:
        def __init__(self):
            self.s = socket.create_connection(("127.0.0.1", 6379), timeout=5)
            self.f = self.s.makefile("rb")
        def cmd(self, *a):
            out = b"*%d\r\n" % len(a)
            for x in a:
                b = str(x).encode()
                out += b"$%d\r\n%s\r\n" % (len(b), b)
            self.s.sendall(out)
            return self.read()
        def read(self):
            line = self.f.readline().rstrip(b"\r\n")
            t, rest = line[:1], line[1:]
            if t == b"+":
                return rest.decode()
            if t == b":":
                return int(rest)
            if t == b"$":
                n = int(rest)
                if n == -1:
                    return None
                return self.f.read(n + 2)[:-2].decode()
            if t == b"*":
                return [self.read() for _ in range(int(rest))]
            return None
    r = R()
    r.cmd("SELECT", 3)
    keys = r.cmd("KEYS", "gaclean:wx:access_token:*") or []
    if keys:
        r.cmd("DEL", *keys)
    return len(keys)

def timed_post(host, port, path, token, tries):
    for i in range(1, tries + 1):
        redis_clear()
        s = socket.create_connection(("127.0.0.1", port), timeout=90)
        t0 = time.time()
        try:
            st, body = request(s, "POST", path, "%s:%d" % (host, port), token)
        except Exception as e:
            print("  第%d次 异常: %s (%.2fs)" % (i, e, time.time() - t0))
            s.close()
            continue
        dt = time.time() - t0
        code = None
        try:
            code = json.loads(body.decode()).get("code")
        except Exception:
            pass
        flag = ""
        if st and "200" in st and code == 200 and dt > 2.0:
            flag = "  <== 超过 2s 且成功（旧配置必 502）"
        print("  第%d次 %s %.2fs body_code=%s%s" % (i, st, dt, code, flag))
        s.close()

print("=== A. 代理层 keep-alive 复用（旧: 5s 关闭；新: 65s）===")
reuse_test("18000 空闲 6s", 18000, 6, "/api/v1/captcha", "127.0.0.1:18000")

print("\n=== B. 后端空闲连接复用（旧: IdleTimeout=1s；新: 60s）===")
reuse_test("8000 空闲 6s", 8000, 6, "/api/v1/captcha", "127.0.0.1:8000")

print("\n=== C. 慢接口出码（清 token 后走微信慢路径，连续 4 次）===")
tk = admin_token()
timed_post("127.0.0.1", 18000, "/api/v1/biz-staff/2/bind-qrcode", tk, 4)

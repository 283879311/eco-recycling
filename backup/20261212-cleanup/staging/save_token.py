import json
d = json.load(open("/tmp/login.json"))
open("/tmp/token.txt", "w").write(d["token"])
print("saved len:", len(d["token"]))

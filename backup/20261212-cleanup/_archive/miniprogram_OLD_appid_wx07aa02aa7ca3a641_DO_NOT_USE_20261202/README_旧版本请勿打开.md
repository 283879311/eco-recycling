# ⚠️ 旧版本备份 —— 请勿用微信开发者工具打开

**归档时间**：2026-12-03
**原路径**：`C:\Users\tcmag\WorkBuddy\2026-11-27-13-53-29\miniprogram.bak-2026-12-02`

## 这是什么

2026-12-02 切换 appid 之前的旧版小程序代码快照，**内容已过期，不要用于开发**。

| 项目 | 本备份（旧） | 当前正式版本 |
|---|---|---|
| appid | `wx07aa02aa7ca3a641` | `wxfe0c85740e8dbf4b` |
| 标题 | 大件清运 | 大件回收通 |
| 定位链路 | 旧版（`request is not a function` 缺陷仍在） | 已重写，含失败原因可见化 |

**当前唯一开发目录**：`C:\Users\tcmag\WorkBuddy\2026-11-27-13-53-29\miniprogram`

## 已做的加固

- 目录名带 `OLD_appid` 和 `DO_NOT_USE`，滚动列表里一眼可辨。
- `project.config.json` 已改名为 `project.config.json.DISABLED_旧appid`，
  开发者工具打开此目录会提示「不是小程序项目」，无法误编译、误上传。
- 同理 `project.private.config.json` 也已禁用。

## 需要恢复时

```bash
cd "C:/Users/tcmag/WorkBuddy/2026-11-27-13-53-29/_archive/miniprogram_OLD_appid_wx07aa02aa7ca3a641_DO_NOT_USE_20261202"
mv "project.config.json.DISABLED_旧appid" project.config.json
mv "project.private.config.json.DISABLED_旧appid" project.private.config.json
```

恢复后**务必另存到新目录**再打开，不要在这个归档目录里直接开发——
否则又会混进「看到的不是最新代码」的坑里。

## 完整性

归档时 30 个文件，md5 与移动前逐一致，无缺失、无损坏。

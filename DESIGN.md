# 設計

## 側邊欄以 daemon log 得知新 chat 與新 send

- 不可改用 chat 事件串流：只有打開該 chat 的視窗會連
- 不可訂閱所有 chat：會收到全部逐字輸出
- `session created`、`session prompt` 不可帶提問內容
- 含插話、排程啟動；不含恢復任務、背景接續、subagent、hook 訊息
- 區網裝置收不到

## Alpine 不提供 Computer use 與 App decompiler

- `cua-driver` 只有 glibc 版，裝 `gcompat` 仍無法啟動
- Ghidra 不在 apk 套件庫；Homebrew 版未驗證

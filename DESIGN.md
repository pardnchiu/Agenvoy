# 設計

## 側邊欄以 daemon log 得知新 chat 與新 send

- 不可改用 chat 事件串流：只有打開該 chat 的視窗會連
- 不可訂閱所有 chat：會收到全部逐字輸出
- `session created`、`session prompt` 不可帶提問內容
- 含插話、排程啟動；不含恢復任務、背景接續、subagent、hook 訊息
- 區網裝置收不到

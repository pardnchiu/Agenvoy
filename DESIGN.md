# 設計

## 側邊欄以 daemon log 得知新 chat 與新 send

- 做法：新建 chat 送 `session created`，新 send 送 `session prompt`，只帶 chat id 與名稱，不帶提問內容
- 為何：每個視窗都會連 daemon log；chat 的事件串流只有打開該 chat 的視窗會連
- 不採用：訂閱所有 chat → 會收到全部對話的逐字輸出
- 範圍：含執行中插話、排程啟動；不含恢復任務、背景接續、subagent、hook 訊息；區網裝置收不到

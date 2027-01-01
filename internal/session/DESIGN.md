# 設計

## temp session 的占用

- 不可只記在記憶體：`agen -p` 與 daemon 是不同程序
- 不可用 PID 檔：強制結束後會殘留

## 重用閒置 temp

- 一律經 `AcquireTemp` 取得
- 不可帶入舊對話、模型設定、路徑授權
- `/v1/send` 回傳的 temp id 不可接續對話，接續用 `chat: true`

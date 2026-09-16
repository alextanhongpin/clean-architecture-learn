pattern for single execution with keys/namespace

```
- fire and forget: sync.LoadOrStore
- lazy execute func once: sync.Map + sync.OnceFunc
- lazy resolve/reject: sync.Map + future ctx cancellation
```

can be combined with weak pointer for data that does not need to persist forever (TTL items)

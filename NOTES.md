## 需求
1. 参考tdesktop使用 `go`+`github.com/gotd/td`+`github.com/egoist/mygo` 重写项目；
2. tdesktop在目录`tdesktop`，可以直接参考研究；
3. td在目录`td`,可以直接参考研究；
4. 重写的项目放到graem目录；
5. 重写的项目名字叫`Graem`,界面显示为`Græm`;
6. Graem的功能、界面交互与tdesktop保持一致，界面实现基于`github.com/egoit/mygo`，与telegram云端通讯使用`github.com/gotd/td`;也就是说使用golang基于mygo、gotd来实现所有tdesktop的功能；
7. graem的log使用zap来打；
8. td使用最新版本（v0.180.0）,mygo使用最新版本(v1.0.0-beta.13);
9. 使用Just （Justfile）来管理、构建项目；

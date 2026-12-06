/ moudle_descrip

- 主要是表现一下模块化的目录设计
- 各个目录下的 能用api的包，不能用internal（go 内置机制）
- login如果要调用user，那就只能通过api包来调用

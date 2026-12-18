Practise01 接收日志：fmt",输出
  Source01 格式化占位符
  Source02 fmt.Sprintf()
  Source03 fmt.Fprintf()
Practise02 输入
  Source01 fmt.Scan...
  Source02 fmt.Sscanf
  Source03 fmt.Fscanf
  Source04 fmt.Fscanf&fmt.Fprintf()
Practise03 fmt.Errorf 与错误链
  Source01 fmt.Errorf
  Source02
Practise04 bufio
  Source01 bufio.Reader
  Test01   动手：读入一条日志
Practise05 解析日志：strings
  Source01 Contains / HasPrefix / HasSuffix：判断包含、前缀、后缀
  Source02 TrimSpace / Trim / TrimPrefix
            / TrimSuffix / TrimLeft / TrimRight：修剪字符串
  Source03 Split / SplitN 将字符串按指定分隔符分割成切片
  Source04 Index / LastIndex
            查找子串在字符串中首次或最后一次出现的位置，找不到则返回-1
  Source05 Replace(n<0会替换所有old子串)
  Source06 Fields 按空白切分，并丢弃空字段
  Source07 ToUpper / ToLower 将字符串转换为大写或小写

Practise06 strconv
  字符串转整数/浮点数
  Source01 Atoi 将字符串转换为 int 类型
  Source02  ParseInt：字符串转任意进制整数
            ParseUint：字符串转无符号整数
            ParseFloat：字符串转浮点数
  整数/浮点数转字符串
  Source03  Itoa nt 转字符串
            FormatInt：任意进制整数转字符串
            FormatUint：FormatInt的无符号整数版本
            FormatFloat：浮点数转字符串
  Source04  字符串扩展
  Test1     动手：把日志拆成三个字段

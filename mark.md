### 一、准备工作（ADT/ADB环境+手机设置）
ADT（Android Development Tools）核心调试工具是**ADB**，先确保：
1. 电脑已配置ADB环境（Android SDK的platform-tools目录加入系统Path），终端输入`adb version`验证
2. 手机与电脑**同局域网**（连同一个Wi‑Fi）
3. 手机开启：**开发者选项→USB调试、无线调试（Android 11+）、网络ADB调试**

### 二、IP无线连接手机（两种方法）
#### 方法1：先USB临时连接，再切无线（最稳，Android全版本）
1. 用USB线连接手机与电脑，终端执行：
   ```bash
   adb devices  # 确认USB连接成功，显示设备序列号
   adb tcpip 5555  # 开启手机5555端口的ADB网络监听
   ```
2. 查看手机IP：设置→WLAN→当前Wi‑Fi详情→IP地址（如`192.168.1.100`）
3. 断开USB线，执行IP连接：
   ```bash
   adb connect 192.168.1.100:5555
   ```
4. 验证连接：`adb devices`，显示`192.168.1.100:5555 device`即成功

#### 方法2：Android 11+ 直接无线配对（无需USB）
1. 手机开发者选项→**无线调试**→开启→**配对设备**，获取配对码+IP端口（如`192.168.1.100:3001`）
2. 终端执行配对：
   ```bash
   adb pair 192.168.1.100:3001
   ```
3. 输入配对码，配对成功后执行连接：
   ```bash
   adb connect 192.168.1.100:5555
   ```

### 三、查看日志+筛选指定APP（核心命令）
#### 1. 获取目标APP包名（必须）
```bash
# 列出所有应用包名
adb shell pm list packages
# 按关键词过滤（如你的应用名）
adb shell pm list packages | findstr "demo"  # Windows
adb shell pm list packages | grep "demo"      # Mac/Linux
# 查看当前前台应用包名（最准）
adb shell dumpsys window | findstr mCurrentFocus  # Windows
adb shell dumpsys window | grep mCurrentFocus      # Mac/Linux
```
示例包名：`com.example.myapp`

#### 2. 精准筛选指定APP日志（3种方案）
##### 方案A：按PID过滤（最精准，实时）
1. 获取APP进程PID：
   ```bash
   adb shell pidof com.example.myapp  # 直接输出PID（如12345）
   ```
2. 只看该PID日志：
   ```bash
   adb logcat --pid=12345 -v threadtime  # 带线程时间，可读性强
   ```
   一键组合命令（自动获取PID）：
   ```bash
   # Windows PowerShell
   adb logcat --pid=$(adb shell pidof com.example.myapp) -v threadtime
   # Mac/Linux
   adb logcat --pid=`adb shell pidof com.example.myapp` -v threadtime
   ```

##### 方案B：按包名关键词过滤（简单，适合调试）
```bash
# Windows
adb logcat -v time | findstr /C:"com.example.myapp"
# Mac/Linux
adb logcat -v time | grep "com.example.myapp"
```

##### 方案C：按日志级别+包名过滤（减少噪音）
只看该APP的Error/Warn日志：
```bash
# Windows
adb logcat *:E | findstr /C:"com.example.myapp"
# Mac/Linux
adb logcat *:E | grep "com.example.myapp"
```

#### 3. 日志保存到文件（方便复盘）
```bash
# 保存指定APP日志到本地log.txt
adb logcat --pid=$(adb shell pidof com.example.myapp) -v time > app_log.txt
```

#### 4. 常用logcat参数
- `-c`：清空日志缓存（先清再抓，避免旧日志干扰）
- `-v threadtime`：显示时间、线程、PID、TAG、内容（推荐）
- `-d`：一次性导出当前所有日志，不持续监听
- `*:E`：只显示Error级别（V/D/I/W/E/F）

### 四、断开无线连接
```bash
adb disconnect 192.168.1.100:5555  # 断开指定IP
adb disconnect  # 断开所有无线设备
```

### 五、常见问题
1. 连接失败：检查同Wi‑Fi、关闭电脑/手机防火墙、重启ADB（`adb kill-server && adb start-server`）
2. 无日志：确认APP已运行、USB调试/无线调试已开启、包名/PID正确
3. PID变化：APP重启后PID会变，重新获取PID即可

需要我把以上所有命令整理成一份可直接复制的**Windows/Mac一键脚本**，方便你快速连接和抓指定包名日志吗？
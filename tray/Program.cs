// agnes-hub-tray — 托盘宿主：把 agnes-hub-go（控制台程序）挂在系统托盘里管理。
// 启动时若 hub 未运行则自动拉起；托盘右键可开控制台 / 重启 / 停止 / 退出。
using System.Diagnostics;
using System.Net.Sockets;
using System.Text;
using System.Threading.Tasks;
using System.Windows.Forms;

static class TrayHost
{
    // 默认路径基于「托盘 exe 所在目录」动态解析，不再硬编码 D:\RJ\... 绝对路径。
    // 这样整个发布包拷到任意目录（U 盘 / 另一台机器 / NAS 映射盘）都能直接跑。
    static string appDir = AppContext.BaseDirectory;
    static string hubExe = Path.Combine(appDir, "agnes-hub-go.exe");
    static string hubArgs = "-host 0.0.0.0 -port 4142";
    static int hubPort = 4142;
    static string consoleUrl = "http://127.0.0.1:4142/console";
    static bool autoStartOnLaunch = true;

    static NotifyIcon tray;
    static ToolStripMenuItem statusItem;
    static Process child;

    static void Main()
    {
        Application.EnableVisualStyles();
        using var mutex = new Mutex(true, "AgnesHubTrayHost_v1", out bool isNew);
        if (!isNew)
        {
            MessageBox.Show("托盘宿主已在运行（请看通知区域的小图标）。", "Agnes Hub 托盘");
            return;
        }

        LoadConfig();

        // 托盘图标：优先用 exe 同目录的 agnes-hub-tray.ico（Agnes 官方标志），缺省回退系统图标
        Icon icon = SystemIcons.Application;
        try
        {
            var icoPath = Path.Combine(AppContext.BaseDirectory, "agnes-hub-tray.ico");
            if (File.Exists(icoPath))
                icon = new Icon(icoPath);
        }
        catch { /* 图标坏了就用默认 */ }

        tray = new NotifyIcon
        {
            Icon = icon,
            Text = "Agnes Hub (端口 " + hubPort + ")",
            Visible = true,
        };

        statusItem = new ToolStripMenuItem("状态：检查中…") { Enabled = false };
        var menu = new ContextMenuStrip();
        menu.Items.Add(statusItem);
        menu.Items.Add(new ToolStripSeparator());
        menu.Items.Add(new ToolStripMenuItem("打开控制台", null, (_, _) => OpenConsole()));
        menu.Items.Add(new ToolStripMenuItem("重启服务", null, (_, _) => Restart()));
        menu.Items.Add(new ToolStripMenuItem("停止服务", null, (_, _) => StopHub()));
        menu.Items.Add(new ToolStripSeparator());
        menu.Items.Add(new ToolStripMenuItem("退出托盘（保留服务）", null, (_, _) => ExitHost(true)));
        menu.Items.Add(new ToolStripMenuItem("退出并停止服务", null, (_, _) => ExitHost(false)));
        tray.ContextMenuStrip = menu;
        tray.DoubleClick += (_, _) => OpenConsole();

        var timer = new System.Threading.Timer(_ =>
        {
            bool up = IsPortListening(hubPort);
            statusItem.Text = up ? $"● 运行中（端口 {hubPort}）" : $"○ 未运行（端口 {hubPort}）";
        }, null, 0, 2000);

        if (autoStartOnLaunch && !IsPortListening(hubPort))
            StartHub();

        Application.Run();
        timer.Dispose();
        tray.Dispose();
    }

    // 读取 exe 同目录的 tray-config.json（可选）。
    // 路径字段支持相对路径（以 exe 目录为基准），也兼容老版本留下的绝对路径。
    static void LoadConfig()
    {
        try
        {
            var cfgPath = Path.Combine(appDir, "tray-config.json");
            if (!File.Exists(cfgPath)) return;
            using var doc = System.Text.Json.JsonDocument.Parse(File.ReadAllText(cfgPath));
            var r = doc.RootElement;
            if (r.TryGetProperty("hubExe", out var a))
            {
                var v = a.GetString();
                if (!string.IsNullOrWhiteSpace(v))
                    hubExe = ResolvePath(v);
            }
            if (r.TryGetProperty("hubArgs", out var b))
            {
                var v = b.GetString();
                if (!string.IsNullOrWhiteSpace(v)) hubArgs = v;
            }
            if (r.TryGetProperty("port", out var c) && c.TryGetInt32(out var p))
            {
                hubPort = p;
                consoleUrl = "http://127.0.0.1:" + p + "/console";
                // 端口改了但 hubArgs 仍是默认（没显式配置）时，同步覆盖 -port，
                // 避免「托盘探测 5000、hub 却起在 4142」这种错位。
                if (hubArgs.Contains("-port 4142"))
                    hubArgs = hubArgs.Replace("-port 4142", "-port " + p);
            }
            if (r.TryGetProperty("autoStartOnLaunch", out var d) &&
                (d.ValueKind == System.Text.Json.JsonValueKind.True || d.ValueKind == System.Text.Json.JsonValueKind.False))
                autoStartOnLaunch = d.GetBoolean();
        }
        catch { /* 配置坏了就用默认值 */ }
    }

    // 把配置里的路径转成绝对路径：绝对路径原样返回，相对路径以 exe 目录为基准。
    static string ResolvePath(string p)
    {
        if (Path.IsPathRooted(p)) return p;
        return Path.GetFullPath(Path.Combine(appDir, p));
    }

    static bool IsPortListening(int port)
    {
        try
        {
            using var client = new TcpClient();
            var ar = client.BeginConnect("127.0.0.1", port, null, null);
            bool done = ar.AsyncState != null && ar.AsyncWaitHandle != null && ar.AsyncWaitHandle.WaitOne(500);
            if (!done) return false;
            client.EndConnect(ar);
            return client.Connected;
        }
        catch { return false; }
    }

    static void StartHub()
    {
        if (!File.Exists(hubExe))
        {
            MessageBox.Show("找不到 hub 程序：\n" + hubExe, "Agnes Hub 托盘",
                MessageBoxButtons.OK, MessageBoxIcon.Warning);
            return;
        }
        try
        {
            child = Process.Start(new ProcessStartInfo
            {
                FileName = hubExe,
                Arguments = hubArgs,
                WorkingDirectory = Path.GetDirectoryName(hubExe),
                UseShellExecute = false,
                CreateNoWindow = true,
            });
        }
        catch (Exception ex)
        {
            MessageBox.Show("启动 hub 失败：" + ex.Message, "Agnes Hub 托盘",
                MessageBoxButtons.OK, MessageBoxIcon.Error);
        }
    }

    static void StopHub()
    {
        var procs = Process.GetProcessesByName("agnes-hub-go");
        if (procs.Length == 0) { statusItem.Text = "状态：未运行"; return; }
        foreach (var p in procs)
        {
            try { p.Kill(entireProcessTree: true); p.Dispose(); } catch { }
        }
        child = null;
    }

    static void Restart()
    {
        StopHub();
        System.Threading.Thread.Sleep(800);
        StartHub();
    }

    static void OpenConsole()
    {
        Process.Start(new ProcessStartInfo(consoleUrl) { UseShellExecute = true });
    }

    static void ExitHost(bool keepHub)
    {
        if (!keepHub)
        {
            var ans = MessageBox.Show("退出托盘并停止 hub 服务？\n（停止后 4142 端口将不可用）",
                "Agnes Hub 托盘", MessageBoxButtons.YesNo, MessageBoxIcon.Question);
            if (ans == DialogResult.Yes) StopHub();
        }
        Application.Exit();
    }
}

import QtQuick
import QtQuick.Controls.Basic
import QtQuick.Layouts
import QtQuick.Window
import QtQuick.Shapes

ApplicationWindow {
    id: win
    visible: true
    width: 1340
    height: 860
    minimumWidth: 1040
    minimumHeight: 700
    title: "kscheck — Steam, Proton & Linux Core"
    color: theme.bg

    // ---- Reactive State ----
    property int currentPage: 0
    property string activeTheme: "aurora"
    property var reportData: ({ games: [], libraries: [], issues: [], log_matches: [], errdb_stats: {}, compat_profiles: [], privileged_fixes: [], fixes: { empty_download_dirs: [], incomplete_compatdirs: [], orphan_compatdirs: [], validate_ids: [], manual_commands: [], broken_symlinks: [] }, env: { core: { gpus: [] }, proton_logs: [], vulkan_icds: [], dri_nodes: [], custom_proton_tools: [] }, cnt_ok: 0, cnt_warn: 0, cnt_fail: 0, health_score: 0, scan_duration_ms: 0 })
    property var testResults: []
    property var exeResult: ({})
    property var diagResult: ({ matches: [], stats: {} })
    property int diagSubTab: 0
    property string profileFilter: "ALL"
    property var selectedProfileIDs: []
    property var updateInfo: ({})
    property var configData: ({ theme: "aurora", notify_on_issues: true, auto_check_updates: true, show_benign_steam_appid: false, low_space_warn_gb: 10, auto_check_hours: 6 })
    property var encyclopedia: []
    property var logsList: []
    property var activityLog: []
    property var selectedGame: null
    property string gameSearch: ""
    property string gameFilter: "ALL"
    property string gameSort: "status"
    property int logSubTab: 0
    property string viewerTitle: "Podgląd logu"
    property string viewerBody: "Wybierz plik raportu lub ~/steam-*.log z listy po lewej."
    property string kernelLogText: "Kliknij „Załaduj logi jądra”, aby odczytać błędy z journalctl -k -b."

    property bool fixDl: true
    property bool fixCompat: true
    property bool fixValidate: true
    property bool fixCache: false
    property bool fixLogs: false

    // Confirm / Root Auth Preview Modal
    property string modalTitle: ""
    property string modalSubtitle: ""
    property string modalBody: ""
    property string modalCmd: ""
    property bool modalNeedsRoot: false
    property var modalCallback: null

    // Toast
    property string toastText: ""
    property string toastLevel: "OK"
    property bool toastVisible: false

    // ---- 6 Curated Themes ----
    readonly property var palettes: ({
        "aurora":   { label: "CachyOS",  bg: "#091012", sidebar: "#0d1619", card: "#111d21", cardAlt: "#17272c", border: "#223940", borderHi: "#32535d", text: "#ebf7f6", muted: "#88aca8", accent: "#2dd4bf", accent2: "#38bdf8", accentFg: "#041a17", ok: "#34d399", warn: "#fbbf24", fail: "#fb7185", info: "#38bdf8", glow: "#14b8a6", isLight: false },
        "midnight": { label: "Midnight", bg: "#090d14", sidebar: "#0e1420", card: "#131b29", cardAlt: "#1a2538", border: "#243248", borderHi: "#354a69", text: "#eef3fa", muted: "#8b9db6", accent: "#38bdf8", accent2: "#6366f1", accentFg: "#05141e", ok: "#34d399", warn: "#fbbf24", fail: "#fb7185", info: "#60a5fa", glow: "#0ea5e9", isLight: false },
        "breeze":   { label: "KDE Dark", bg: "#14161a", sidebar: "#1a1d22", card: "#20242b", cardAlt: "#282d36", border: "#353c48", borderHi: "#4b5566", text: "#eff0f1", muted: "#9aa2ae", accent: "#3daee9", accent2: "#1d99f3", accentFg: "#06151e", ok: "#2ecc71", warn: "#fdbc4b", fail: "#da4453", info: "#3daee9", glow: "#3daee9", isLight: false },
        "emerald":  { label: "Emerald",  bg: "#09120e", sidebar: "#0e1914", card: "#13221c", cardAlt: "#1a2f27", border: "#254236", borderHi: "#355d4c", text: "#e8f6ef", muted: "#88ad9b", accent: "#34d399", accent2: "#2dd4bf", accentFg: "#041910", ok: "#4ade80", warn: "#fbbf24", fail: "#fb7185", info: "#60a5fa", glow: "#10b981", isLight: false },
        "amber":    { label: "Amber",    bg: "#120f0b", sidebar: "#18140f", card: "#211b14", cardAlt: "#2b2319", border: "#3f3224", borderHi: "#594632", text: "#f7efe4", muted: "#b59f86", accent: "#f59e0b", accent2: "#fb923c", accentFg: "#1a1002", ok: "#34d399", warn: "#fbbf24", fail: "#fb7185", info: "#60a5fa", glow: "#f59e0b", isLight: false },
        "light":    { label: "Daylight", bg: "#f1f5f9", sidebar: "#e8eef5", card: "#ffffff", cardAlt: "#f6f8fb", border: "#d2dce7", borderHi: "#b4c3d6", text: "#0f172a", muted: "#53647a", accent: "#0284c7", accent2: "#0d9488", accentFg: "#ffffff", ok: "#059669", warn: "#d97706", fail: "#e11d48", info: "#2563eb", glow: "#38bdf8", isLight: true }
    })
    readonly property var theme: palettes[activeTheme] || palettes["aurora"]
    readonly property var envInfo: (reportData && reportData.env) ? reportData.env : ({ core: { gpus: [] }, vulkan_icds: [], dri_nodes: [], custom_proton_tools: [], proton_logs: [] })
    readonly property var coreInfo: (envInfo && envInfo.core) ? envInfo.core : ({ gpus: [] })
    readonly property var fixesInfo: (reportData && reportData.fixes) ? reportData.fixes : ({ empty_download_dirs: [], incomplete_compatdirs: [], orphan_compatdirs: [], validate_ids: [], manual_commands: [], broken_symlinks: [] })

    function iconUrl(name) {
        return backend.assetsBaseUrl + "/icons/" + name + ".svg"
    }

    function plainNotes(md) {
        if (!md) return ""
        return String(md)
            .replace(/^#{1,4}\s+/gm, "")
            .replace(/\*\*/g, "")
            .replace(/`/g, "")
            .trim()
    }

    function statusColor(sev) {
        if (sev === "BLAD") return theme.fail
        if (sev === "UWAGA") return theme.warn
        if (sev === "OK") return theme.ok
        return theme.info
    }

    function catColor(cat) {
        if (cat === "UPRAWNIENIA") return theme.fail
        if (cat === "GAMING") return theme.accent2
        if (cat === "PAKIETY") return theme.info
        return theme.ok
    }

    function scoreColor(s) {
        if (s >= 82) return theme.ok
        if (s >= 55) return theme.warn
        return theme.fail
    }

    function fmtBytes(n) {
        if (!n || n <= 0) return "0 B"
        var units = ["B", "KB", "MB", "GB", "TB"]
        var v = Number(n)
        for (var i = 0; i < units.length; i++) {
            if (v < 1024 || i === units.length - 1) {
                return (i < 2 ? Math.round(v) : v.toFixed(1)) + " " + units[i]
            }
            v /= 1024
        }
        return n + " B"
    }

    function maxGameSize() {
        var list = (reportData && reportData.games) ? reportData.games : []
        var mx = 1
        for (var i = 0; i < list.length; i++) {
            if ((list[i].size_on_disk || 0) > mx) mx = list[i].size_on_disk
        }
        return mx
    }

    function toggleProfileID(pid) {
        var arr = selectedProfileIDs.slice()
        var idx = arr.indexOf(pid)
        if (idx >= 0) arr.splice(idx, 1)
        else arr.push(pid)
        selectedProfileIDs = arr
    }

    function filteredProfiles() {
        var list = (reportData && reportData.compat_profiles) ? reportData.compat_profiles : []
        if (profileFilter === "ALL") return list
        if (profileFilter === "REC") return list.filter(function(p) { return Boolean(p.recommended) })
        return list.filter(function(p) { return p.category === profileFilter })
    }

    function combinedLaunchOption() {
        var list = (reportData && reportData.compat_profiles) ? reportData.compat_profiles : []
        var envs = []
        var wrappers = []
        var trailing = []
        for (var i = 0; i < list.length; i++) {
            var p = list[i]
            if (selectedProfileIDs.indexOf(p.id) === -1 || !p.launch_option) continue
            var parts = String(p.launch_option).split("%command%")
            var before = (parts[0] || "").trim()
            var after = (parts[1] || "").trim()
            if (before) {
                if (before.indexOf("gamescope ") === 0) {
                    wrappers.push(before)
                } else {
                    var toks = before.split(/\s+/)
                    for (var j = 0; j < toks.length; j++) {
                        var t = toks[j]
                        if (!t) continue
                        if (t.indexOf("=") > 0) {
                            if (envs.indexOf(t) === -1) envs.push(t)
                        } else {
                            if (wrappers.indexOf(t) === -1) wrappers.push(t)
                        }
                    }
                }
            }
            if (after && trailing.indexOf(after) === -1) trailing.push(after)
        }
        var cmd = []
        if (envs.length > 0) cmd.push(envs.join(" "))
        if (wrappers.length > 0) cmd.push(wrappers.join(" "))
        cmd.push("%command%")
        if (trailing.length > 0) cmd.push(trailing.join(" "))
        return cmd.join(" ")
    }

    function confirmFixAction(actionId, label, appid) {
        if (!actionId) return
        var gid = appid ? String(appid) : ""
        if (actionId.indexOf("priv:") === 0) {
            openConfirm(label || "Naprawa Linux Core", "Wymaga uprawnień root (Polkit / pkexec)", "Uruchamia bezpieczną, ściśle określoną zmianę systemową przez natywne okno Polkit.", "", true, function() { backend.runFixAction(actionId, gid) })
        } else if (actionId === "clean_shaders") {
            openConfirm("Odśwież shadercache", gid ? ("AppID " + gid) : "Wszystkie katalogi shadercache", "Przeniesie cache shaderów do kopii zapasowej .bak_<data>. Wymaga zamkniętego Steam.", "", false, function() { backend.runFixAction(actionId, gid) })
        } else if (actionId === "clean_cache") {
            openConfirm("Odśwież cache Steam", "htmlcache / httpcache / appinfo.vdf", "Przeniesie pamięć podręczną Steam do kopii zapasowej .bak_<data>. Wymaga zamkniętego Steam.", "", false, function() { backend.runFixAction(actionId, gid) })
        } else if (actionId === "reset_prefix") {
            openConfirm("Reset prefiksu Proton", gid ? ("AppID " + gid) : "Wybierz grę w zakładce Gry", "Przeniesie compatdata/<ID> do kopii zapasowej .bak_<data>. Wymaga zamkniętego Steam.", "", false, function() { backend.runFixAction(actionId, gid) })
        } else if (actionId === "stop_hung") {
            openConfirm("Zakończ wiszące procesy Wine/Proton", "Bezpieczny sygnał SIGTERM", "Kończy wyłącznie procesy wineserver, steam-runtime-supervisor oraz proton należące do bieżącego użytkownika (bez kill -9 i bez zamykania Steam).", "", false, function() { backend.runFixAction(actionId, gid) })
        } else {
            backend.runFixAction(actionId, gid)
        }
    }

    function openConfirm(title, subtitle, body, cmd, needsRoot, cb) {
        modalTitle = title
        modalSubtitle = subtitle || ""
        modalBody = body
        modalCmd = cmd || ""
        modalNeedsRoot = Boolean(needsRoot)
        modalCallback = cb
        confirmOverlay.visible = true
    }

    function filteredGames() {
        var list = (reportData && reportData.games) ? reportData.games.slice() : []
        var q = gameSearch.trim().toLowerCase()
        var out = []
        for (var i = 0; i < list.length; i++) {
            var g = list[i]
            if (gameFilter === "BLAD" && g.status !== "BLAD") continue
            if (gameFilter === "UWAGA" && g.status !== "UWAGA") continue
            if (gameFilter === "OK" && g.status !== "OK") continue
            if (gameFilter === "TOOLS" && !g.is_compat_tool) continue
            if (q && g.name.toLowerCase().indexOf(q) === -1 && String(g.appid).indexOf(q) === -1) continue
            out.push(g)
        }
        out.sort(function(a, b) {
            if (gameSort === "name") return a.name.toLowerCase().localeCompare(b.name.toLowerCase())
            if (gameSort === "size") return (b.size_on_disk || 0) - (a.size_on_disk || 0)
            if (gameSort === "appid") return Number(a.appid) - Number(b.appid)
            var ord = { "BLAD": 0, "UWAGA": 1, "OK": 2 }
            var d = (ord[a.status] !== undefined ? ord[a.status] : 3) - (ord[b.status] !== undefined ? ord[b.status] : 3)
            return d !== 0 ? d : a.name.toLowerCase().localeCompare(b.name.toLowerCase())
        })
        return out
    }

    function syncState() {
        try { reportData = JSON.parse(backend.reportJson || "{}") } catch (e) {}
        try { configData = JSON.parse(backend.configJson || "{}") } catch (e) {}
        try { encyclopedia = JSON.parse(backend.encyclopediaJson || "[]") } catch (e) {}
        try { logsList = JSON.parse(backend.logsListJson || "[]") } catch (e) {}
        if (configData && configData.theme && palettes[configData.theme]) {
            activeTheme = configData.theme
        }
    }

    Connections {
        target: backend
        function onStateChanged() { syncState() }
        function onTestsUpdated() { try { testResults = JSON.parse(backend.testsJson || "[]") } catch (e) {} }
        function onExeResultChanged() { try { exeResult = JSON.parse(backend.exeResultJson || "{}") } catch (e) {} }
        function onDiagResultChanged() { try { diagResult = JSON.parse(backend.diagResultJson || "{}") } catch (e) {} }
        function onUpdateInfoChanged() { try { updateInfo = JSON.parse(backend.updateJson || "{}") } catch (e) {} }
        function onKernelLogsReady(txt) { kernelLogText = txt }
        function onLogAdded(sev, msg) {
            var copy = activityLog.slice()
            copy.push({ sev: sev, msg: msg, ts: Qt.formatTime(new Date(), "hh:mm:ss") })
            if (copy.length > 220) copy = copy.slice(copy.length - 220)
            activityLog = copy
        }
        function onToastRequested(sev, msg) {
            toastLevel = sev
            toastText = msg
            toastVisible = true
            toastTimer.restart()
        }
        function onLogContentReady(t, b) { viewerTitle = t; viewerBody = b }
    }

    Timer { id: toastTimer; interval: 4400; onTriggered: toastVisible = false }

    Component.onCompleted: {
        syncState()
        backend.startup()
    }

    // ---- Silky Smooth Ambient Backdrop (Canvas RadialGradient) ----
    Canvas {
        id: backdropCanvas
        anchors.fill: parent
        z: 0
        onWidthChanged: requestPaint()
        onHeightChanged: requestPaint()
        Connections { target: win; function onActiveThemeChanged() { backdropCanvas.requestPaint() } }
        onPaint: {
            var ctx = getContext("2d")
            ctx.clearRect(0, 0, width, height)
            if (theme.isLight) return

            var g1 = ctx.createRadialGradient(width * 0.35, -40, 20, width * 0.35, -40, 560)
            g1.addColorStop(0.0, Qt.rgba(theme.glow.r, theme.glow.g, theme.glow.b, 0.14).toString())
            g1.addColorStop(0.55, Qt.rgba(theme.glow.r, theme.glow.g, theme.glow.b, 0.04).toString())
            g1.addColorStop(1.0, "transparent")
            ctx.fillStyle = g1
            ctx.fillRect(0, 0, width, height)

            var g2 = ctx.createRadialGradient(width * 0.96, height * 0.94, 10, width * 0.96, height * 0.94, 480)
            g2.addColorStop(0.0, Qt.rgba(theme.accent2.r, theme.accent2.g, theme.accent2.b, 0.10).toString())
            g2.addColorStop(0.6, Qt.rgba(theme.accent2.r, theme.accent2.g, theme.accent2.b, 0.02).toString())
            g2.addColorStop(1.0, "transparent")
            ctx.fillStyle = g2
            ctx.fillRect(0, 0, width, height)
        }
    }

    // ---- Reusable Design System Components ----

    component VecIcon: Image {
        id: vi
        property string name: ""
        property int size: 17
        property color color: theme.text
        width: size
        height: size
        Layout.preferredWidth: size
        Layout.preferredHeight: size
        source: vi.name ? backend.iconUrl(vi.name, vi.color.toString()) : ""
        sourceSize.width: vi.size * 2
        sourceSize.height: vi.size * 2
        fillMode: Image.PreserveAspectFit
        smooth: true
        cache: true
    }

    component IconBadge: Rectangle {
        property string iconName: ""
        property color tint: theme.accent
        property int boxSize: 34
        property int iconSize: 17
        width: boxSize; height: boxSize
        implicitWidth: boxSize; implicitHeight: boxSize
        radius: Math.round(boxSize * 0.28)
        color: Qt.rgba(tint.r, tint.g, tint.b, 0.14)
        border.width: 1
        border.color: Qt.rgba(tint.r, tint.g, tint.b, 0.30)
        VecIcon {
            anchors.centerIn: parent
            name: parent.iconName
            size: parent.iconSize
            color: parent.tint
        }
    }

    component Card: Rectangle {
        color: theme.card
        border.color: theme.border
        border.width: 1
        radius: 14
        // Crisp 1px top sheen on dark themes
        Rectangle {
            visible: !theme.isLight
            anchors.top: parent.top
            anchors.left: parent.left
            anchors.right: parent.right
            anchors.leftMargin: 14
            anchors.rightMargin: 14
            height: 1
            color: "#ffffff"
            opacity: 0.055
        }
    }

    component Pill: Rectangle {
        property string label: ""
        property string iconName: ""
        property color badgeColor: theme.ok
        height: 24
        radius: 12
        implicitWidth: pRow.implicitWidth + 16
        width: implicitWidth
        color: Qt.rgba(badgeColor.r, badgeColor.g, badgeColor.b, 0.14)
        border.color: Qt.rgba(badgeColor.r, badgeColor.g, badgeColor.b, 0.38)
        border.width: 1
        Row {
            id: pRow
            anchors.centerIn: parent
            spacing: 5
            VecIcon {
                visible: Boolean(parent.parent.iconName)
                anchors.verticalCenter: parent.verticalCenter
                name: parent.parent.iconName
                size: 12
                color: parent.parent.badgeColor
            }
            Text {
                anchors.verticalCenter: parent.verticalCenter
                text: parent.parent.label
                color: parent.parent.badgeColor
                font.pixelSize: 10
                font.bold: true
                font.letterSpacing: 0.4
            }
        }
    }

    component ActionBtn: Rectangle {
        id: ab
        property string text: ""
        property string iconName: ""
        property bool primary: false
        property bool danger: false
        signal clicked()
        height: 36
        implicitWidth: abRow.implicitWidth + 28
        implicitHeight: 36
        width: implicitWidth
        radius: 10
        opacity: enabled ? 1.0 : 0.72
        Layout.fillWidth: false
        Layout.preferredWidth: implicitWidth
        Layout.preferredHeight: height
        color: {
            if (!enabled) return theme.cardAlt
            if (primary) return abMa.pressed ? Qt.darker(theme.accent, 1.15) : (abMa.containsMouse ? Qt.lighter(theme.accent, 1.09) : theme.accent)
            if (danger) return abMa.containsMouse ? Qt.rgba(theme.fail.r, theme.fail.g, theme.fail.b, 0.24) : Qt.rgba(theme.fail.r, theme.fail.g, theme.fail.b, 0.12)
            return abMa.containsMouse ? theme.cardAlt : theme.card
        }
        border.width: (primary && enabled) ? 0 : 1
        border.color: !enabled ? theme.border : (danger ? theme.fail : (abMa.containsMouse ? theme.borderHi : theme.border))
        Behavior on color { ColorAnimation { duration: 110 } }
        Row {
            id: abRow
            anchors.centerIn: parent
            spacing: 7
            VecIcon {
                visible: Boolean(ab.iconName)
                anchors.verticalCenter: parent.verticalCenter
                name: ab.iconName
                size: 14
                color: !ab.enabled ? theme.muted : (ab.primary ? theme.accentFg : (ab.danger ? theme.fail : theme.text))
            }
            Text {
                anchors.verticalCenter: parent.verticalCenter
                text: ab.text
                font.pixelSize: 12
                font.bold: true
                color: !ab.enabled ? theme.muted : (ab.primary ? theme.accentFg : (ab.danger ? theme.fail : theme.text))
            }
        }
        MouseArea {
            id: abMa
            anchors.fill: parent
            hoverEnabled: true
            enabled: ab.enabled
            cursorShape: enabled ? Qt.PointingHandCursor : Qt.ArrowCursor
            onClicked: ab.clicked()
        }
    }

    component ToggleSwitch: Rectangle {
        id: ts
        property bool checked: false
        signal toggled(bool value)
        width: 44; height: 24
        implicitWidth: 44; implicitHeight: 24
        radius: 12
        color: checked ? theme.accent : theme.border
        border.width: 1
        border.color: checked ? Qt.lighter(theme.accent, 1.12) : theme.borderHi
        Behavior on color { ColorAnimation { duration: 140 } }
        Rectangle {
            width: 18; height: 18; radius: 9
            y: 2
            x: ts.checked ? (ts.width - width - 3) : 3
            color: ts.checked ? theme.accentFg : (theme.isLight ? "#ffffff" : "#d8e4ec")
            Behavior on x { NumberAnimation { duration: 150; easing.type: Easing.OutCubic } }
        }
        MouseArea {
            anchors.fill: parent
            cursorShape: Qt.PointingHandCursor
            onClicked: ts.toggled(!ts.checked)
        }
    }

    component RepairTile: Rectangle {
        id: rt
        property string iconName: "repair"
        property color tint: theme.accent
        property string title: ""
        property string subtitle: ""
        property int count: -1
        property bool checked: false
        signal toggled(bool value)
        Layout.fillWidth: true
        implicitHeight: 64
        radius: 11
        color: checked ? Qt.rgba(tint.r, tint.g, tint.b, 0.08) : (rtMa.containsMouse ? theme.cardAlt : Qt.rgba(theme.cardAlt.r, theme.cardAlt.g, theme.cardAlt.b, 0.45))
        border.width: 1
        border.color: checked ? Qt.rgba(tint.r, tint.g, tint.b, 0.36) : theme.border
        Behavior on color { ColorAnimation { duration: 120 } }
        Behavior on border.color { ColorAnimation { duration: 120 } }
        MouseArea {
            id: rtMa
            anchors.fill: parent
            hoverEnabled: true
            cursorShape: Qt.PointingHandCursor
            onClicked: rt.toggled(!rt.checked)
        }
        RowLayout {
            anchors.fill: parent
            anchors.leftMargin: 14
            anchors.rightMargin: 16
            spacing: 13
            IconBadge { iconName: rt.iconName; tint: rt.tint; boxSize: 36; iconSize: 17 }
            ColumnLayout {
                Layout.fillWidth: true
                spacing: 2
                Text { text: rt.title; color: theme.text; font.bold: true; font.pixelSize: 13; elide: Text.ElideRight; Layout.fillWidth: true }
                Text { text: rt.subtitle; color: theme.muted; font.pixelSize: 11; elide: Text.ElideRight; Layout.fillWidth: true }
            }
            Pill {
                visible: rt.count >= 0
                label: String(rt.count)
                badgeColor: rt.count > 0 ? rt.tint : theme.muted
            }
            ToggleSwitch {
                checked: rt.checked
                onToggled: function(v) { rt.toggled(v) }
            }
        }
    }

    // ---- Main Layout Shell ----
    RowLayout {
        anchors.fill: parent
        spacing: 0
        z: 1

        // Sidebar Navigation Rail
        Rectangle {
            Layout.fillHeight: true
            Layout.preferredWidth: 252
            color: theme.sidebar
            Rectangle { anchors.right: parent.right; anchors.top: parent.top; anchors.bottom: parent.bottom; width: 1; color: theme.border }

            ColumnLayout {
                anchors.fill: parent
                anchors.margins: 16
                spacing: 6

                // Brand Logo Block
                RowLayout {
                    Layout.fillWidth: true
                    spacing: 12
                    Layout.topMargin: 2
                    Layout.bottomMargin: 16
                    Image {
                        source: backend.assetsBaseUrl + "/kscheck.svg"
                        sourceSize.width: 84
                        sourceSize.height: 84
                        width: 42; height: 42
                        smooth: true
                        fillMode: Image.PreserveAspectFit
                    }
                    ColumnLayout {
                        Layout.fillWidth: true
                        spacing: 1
                        Text { text: "kscheck"; color: theme.text; font.bold: true; font.pixelSize: 19; font.letterSpacing: 0.3 }
                        RowLayout {
                            spacing: 6
                            Text { text: "v" + backend.version; color: theme.accent; font.pixelSize: 11; font.bold: true }
                            Rectangle { width: 3; height: 3; radius: 2; color: theme.muted }
                            Text { text: "Go Engine"; color: theme.muted; font.pixelSize: 11 }
                        }
                    }
                }

                // Section label
                Text {
                    text: "NAWIGACJA"
                    color: theme.muted
                    font.pixelSize: 10
                    font.bold: true
                    font.letterSpacing: 1.2
                    Layout.leftMargin: 10
                    Layout.bottomMargin: 2
                }

                Repeater {
                    model: [
                        { idx: 0, icon: "dashboard", label: "Przegląd" },
                        { idx: 1, icon: "games", label: "Gry i manifesty" },
                        { idx: 2, icon: "repair", label: "Auto-Naprawa" },
                        { idx: 3, icon: "cpu", label: "Linux Core" },
                        { idx: 4, icon: "activity", label: "Testy na żywo" },
                        { idx: 5, icon: "search-file", label: "Diagnoza błędów" },
                        { idx: 6, icon: "settings", label: "Aktualizacje i Opcje" },
                        { idx: 7, icon: "book", label: "Logi i pomoc" }
                    ]
                    delegate: Rectangle {
                        Layout.fillWidth: true
                        height: 40
                        radius: 10
                        readonly property bool active: win.currentPage === modelData.idx
                        color: active ? Qt.rgba(theme.accent.r, theme.accent.g, theme.accent.b, 0.14) : (nMa.containsMouse ? theme.card : "transparent")
                        border.width: active ? 1 : 0
                        border.color: Qt.rgba(theme.accent.r, theme.accent.g, theme.accent.b, 0.38)
                        Behavior on color { ColorAnimation { duration: 100 } }

                        Rectangle {
                            visible: active
                            width: 3; height: 20; radius: 2
                            anchors.left: parent.left
                            anchors.leftMargin: 5
                            anchors.verticalCenter: parent.verticalCenter
                            color: theme.accent
                        }

                        RowLayout {
                            anchors.fill: parent
                            anchors.leftMargin: 15
                            anchors.rightMargin: 10
                            spacing: 12
                            VecIcon {
                                name: modelData.icon
                                size: 17
                                color: active ? theme.accent : theme.muted
                            }
                            Text {
                                text: modelData.label
                                color: active ? theme.text : theme.muted
                                font.pixelSize: 13
                                font.bold: active
                                Layout.fillWidth: true
                                elide: Text.ElideRight
                            }
                            Rectangle {
                                visible: modelData.idx === 6 && Boolean(updateInfo && updateInfo.update_available)
                                width: 8; height: 8; radius: 4
                                color: theme.warn
                            }
                        }
                        MouseArea {
                            id: nMa
                            anchors.fill: parent
                            hoverEnabled: true
                            cursorShape: Qt.PointingHandCursor
                            onClicked: { win.currentPage = modelData.idx; win.selectedGame = null }
                        }
                    }
                }

                Item { Layout.fillHeight: true }

                // System Status Card
                Card {
                    Layout.fillWidth: true
                    implicitHeight: sideSys.implicitHeight + 24
                    ColumnLayout {
                        id: sideSys
                        anchors.fill: parent
                        anchors.margins: 12
                        spacing: 7
                        RowLayout {
                            Layout.fillWidth: true
                            spacing: 9
                            IconBadge { iconName: "cpu"; tint: theme.accent; boxSize: 28; iconSize: 14 }
                            ColumnLayout {
                                Layout.fillWidth: true
                                spacing: 0
                                Text {
                                    text: win.envInfo.distro_name || "Linux"
                                    color: theme.text; font.bold: true; font.pixelSize: 12
                                    elide: Text.ElideRight; Layout.fillWidth: true
                                }
                                Text {
                                    text: (win.envInfo.desktop || "?") + " · " + (win.envInfo.session_type || "?")
                                    color: theme.muted; font.pixelSize: 10
                                }
                            }
                        }
                        Rectangle { Layout.fillWidth: true; height: 1; color: theme.border }
                        RowLayout {
                            Layout.fillWidth: true; spacing: 7
                            Rectangle { width: 7; height: 7; radius: 4; color: reportData.steam_running ? theme.warn : theme.ok }
                            Text { text: reportData.steam_running ? "Steam uruchomiony" : "Steam zamknięty"; color: theme.muted; font.pixelSize: 11; Layout.fillWidth: true }
                        }
                        RowLayout {
                            Layout.fillWidth: true; spacing: 7
                            Rectangle { width: 7; height: 7; radius: 4; color: win.coreInfo.polkit_agent ? theme.ok : theme.warn }
                            Text { text: win.coreInfo.polkit_agent ? "Polkit aktywny" : "Polkit / sudo"; color: theme.muted; font.pixelSize: 11; Layout.fillWidth: true }
                        }
                    }
                }

                // Sleek DRY-RUN Switch Card
                Card {
                    Layout.fillWidth: true
                    height: 46
                    color: backend.dryRun ? Qt.rgba(theme.warn.r, theme.warn.g, theme.warn.b, 0.12) : theme.card
                    border.color: backend.dryRun ? theme.warn : theme.border
                    RowLayout {
                        anchors.fill: parent
                        anchors.leftMargin: 13
                        anchors.rightMargin: 12
                        spacing: 8
                        VecIcon { name: "shield"; size: 15; color: backend.dryRun ? theme.warn : theme.muted }
                        Text {
                            text: "Tryb DRY-RUN"
                            color: backend.dryRun ? theme.warn : theme.text
                            font.pixelSize: 12
                            font.bold: true
                            Layout.fillWidth: true
                        }
                        ToggleSwitch {
                            checked: backend.dryRun
                            onToggled: function(v) { backend.setDryRun(v) }
                        }
                    }
                }
            }
        }

        // Right Workspace
        ColumnLayout {
            Layout.fillWidth: true
            Layout.fillHeight: true
            spacing: 0

            // Clean Tight Top Action Bar
            Rectangle {
                Layout.fillWidth: true
                height: 70
                color: "transparent"
                Rectangle { anchors.bottom: parent.bottom; anchors.left: parent.left; anchors.right: parent.right; height: 1; color: theme.border }
                RowLayout {
                    anchors.fill: parent
                    anchors.leftMargin: 28
                    anchors.rightMargin: 26
                    spacing: 10

                    ColumnLayout {
                        Layout.fillWidth: true
                        spacing: 2
                        Text {
                            text: [
                                "Centrum diagnostyki",
                                "Gry i manifesty",
                                "Auto-Naprawa i Root / Polkit",
                                "Linux Core i Kernel",
                                "Aktywne testy równoległe",
                                "Diagnoza błędów i Missing .exe",
                                "Aktualizacje i Auto-Konfiguracja",
                                "Logi i encyklopedia"
                            ][win.currentPage]
                            color: theme.text; font.bold: true; font.pixelSize: 19
                        }
                        Text {
                            text: "Silnik Go · " + (reportData.scan_duration_ms || 0) + " ms" + (win.envInfo.kernel ? (" · kernel " + win.envInfo.kernel) : "")
                            color: theme.muted; font.pixelSize: 11
                        }
                    }

                    Pill {
                        visible: Boolean(reportData.scan_duration_ms)
                        iconName: "zap"
                        label: (reportData.scan_duration_ms || 0) + " ms"
                        badgeColor: theme.accent2
                        Layout.fillWidth: false
                        Layout.preferredWidth: implicitWidth
                    }
                    ActionBtn { iconName: "refresh"; text: "Skanuj"; enabled: !backend.busy; onClicked: backend.scan() }
                    ActionBtn {
                        iconName: "activity"; text: "Testuj GPU"; enabled: !backend.busy
                        onClicked: { win.currentPage = 4; backend.runAllTests() }
                    }
                    ActionBtn {
                        iconName: "sparkle"; text: "Napraw wszystko"; primary: true; enabled: !backend.busy
                        onClicked: {
                            openConfirm(
                                "Auto-Naprawa użytkownika",
                                "Bezpieczne, odwracalne akcje bez hasła",
                                "• Puste downloading/: " + (win.fixesInfo.empty_download_dirs || []).length +
                                "\n• Niepełne compatdata/ (.bak): " + (win.fixesInfo.incomplete_compatdirs || []).length +
                                "\n• Weryfikacje Steam: " + (win.fixesInfo.validate_ids || []).length +
                                "\n\n" + (backend.dryRun ? "TRYB DRY-RUN: żadne pliki nie zostaną zmienione." : "Zapisy gier oraz AppID 480 (Spacewar) są pomijane."),
                                "",
                                false,
                                function() { win.currentPage = 2; backend.runFixAll(true, true, true, false, false) }
                            )
                        }
                    }
                }
            }

            // Update Banner
            Rectangle {
                visible: Boolean(updateInfo && updateInfo.update_available)
                Layout.fillWidth: true
                Layout.leftMargin: 26; Layout.rightMargin: 26; Layout.topMargin: 14
                height: 50; radius: 12
                color: Qt.rgba(theme.accent.r, theme.accent.g, theme.accent.b, 0.14)
                border.width: 1; border.color: theme.accent
                RowLayout {
                    anchors.fill: parent; anchors.leftMargin: 16; anchors.rightMargin: 12; spacing: 12
                    VecIcon { name: "download"; size: 17; color: theme.accent }
                    Text {
                        text: "Dostępna nowa wersja kscheck v" + (updateInfo.latest_version || "") + " (obecna: v" + backend.version + ") — weryfikacja SHA-256"
                        color: theme.text; font.bold: true; font.pixelSize: 12; Layout.fillWidth: true
                    }
                    ActionBtn {
                        iconName: "download"; text: "Aktualizuj"; primary: true; height: 32; enabled: !backend.busy
                        onClicked: openConfirm("Auto-Aktualizacja kscheck", "Weryfikacja SHA-256 z GitHub Releases", "Pobiera i atomowo podmienia binarkę Go oraz interfejs QML (kopia poprzedniej wersji: .prev).", "", false, function() { backend.applyUpdate() })
                    }
                }
            }

            // Pages Stack
            StackLayout {
                Layout.fillWidth: true
                Layout.fillHeight: true
                currentIndex: win.currentPage

                // === 0: PRZEGLĄD ===
                ScrollView {
                    clip: true; contentWidth: availableWidth
                    ColumnLayout {
                        width: parent.width; spacing: 18
                        Item { height: 8 }

                        // Hero Status Card
                        Card {
                            Layout.fillWidth: true
                            Layout.leftMargin: 26; Layout.rightMargin: 26
                            implicitHeight: heroRow.implicitHeight + 40
                            RowLayout {
                                id: heroRow
                                anchors.fill: parent; anchors.margins: 20
                                spacing: 26

                                Item {
                                    width: 128; height: 128
                                    Shape {
                                        anchors.fill: parent
                                        preferredRendererType: Shape.CurveRenderer
                                        ShapePath {
                                            fillColor: "transparent"
                                            strokeColor: theme.border
                                            strokeWidth: 11
                                            capStyle: ShapePath.RoundCap
                                            PathAngleArc { centerX: 64; centerY: 64; radiusX: 52; radiusY: 52; startAngle: -90; sweepAngle: 360 }
                                        }
                                        ShapePath {
                                            fillColor: "transparent"
                                            strokeColor: win.scoreColor(reportData.health_score || 0)
                                            strokeWidth: 11
                                            capStyle: ShapePath.RoundCap
                                            PathAngleArc { centerX: 64; centerY: 64; radiusX: 52; radiusY: 52; startAngle: -90; sweepAngle: Math.max(4, (reportData.health_score || 0) * 3.6) }
                                        }
                                    }
                                    Column {
                                        anchors.centerIn: parent
                                        Text { anchors.horizontalCenter: parent.horizontalCenter; text: String(reportData.health_score || 0); color: theme.text; font.bold: true; font.pixelSize: 33 }
                                        Text { anchors.horizontalCenter: parent.horizontalCenter; text: "SCORE"; color: theme.muted; font.pixelSize: 10; font.bold: true; font.letterSpacing: 1.4 }
                                    }
                                }

                                ColumnLayout {
                                    Layout.fillWidth: true; spacing: 9
                                    RowLayout {
                                        spacing: 8
                                        Pill {
                                            iconName: (reportData.cnt_fail > 0) ? "alert" : "check"
                                            label: (reportData.cnt_fail > 0) ? "WYMAGA NAPRAWY" : ((reportData.cnt_warn > 0) ? "DROBNE UWAGI" : "WSZYSTKO OK")
                                            badgeColor: win.scoreColor(reportData.health_score || 0)
                                        }
                                        Pill { iconName: "zap"; label: "Go · " + (reportData.scan_duration_ms || 0) + " ms"; badgeColor: theme.accent2 }
                                    }
                                    Text {
                                        text: (reportData.cnt_fail > 0) ? "Wykryto błędy wymagające naprawy" : ((reportData.cnt_warn > 0) ? "Steam i system działają dobrze — kilka pozycji do sprawdzenia" : "Steam, Proton i Linux Core są w świetnej kondycji")
                                        color: theme.text; font.bold: true; font.pixelSize: 19; wrapMode: Text.WordWrap; Layout.fillWidth: true
                                    }
                                    Text {
                                        text: "OK: " + (reportData.cnt_ok || 0) + "  ·  Uwagi: " + (reportData.cnt_warn || 0) + "  ·  Błędy: " + (reportData.cnt_fail || 0) + "  ·  Wersje Proton: " + ((reportData.compat_tools || []).length + (win.envInfo.custom_proton_tools || []).length)
                                        color: theme.muted; font.pixelSize: 13
                                    }
                                    RowLayout {
                                        spacing: 8; Layout.topMargin: 4
                                        ActionBtn { iconName: "cpu"; text: "Linux Core"; height: 33; onClicked: win.currentPage = 3 }
                                        ActionBtn { iconName: "search-file"; text: "Analizuj błąd"; height: 33; onClicked: { win.diagSubTab = 0; win.currentPage = 5 } }
                                        ActionBtn { iconName: "download"; text: "Sprawdź aktualizacje"; height: 33; enabled: !backend.busy; onClicked: backend.checkUpdates() }
                                    }
                                }
                            }
                        }

                        // 4 Sleek KPI Cards
                        RowLayout {
                            Layout.fillWidth: true
                            Layout.leftMargin: 26; Layout.rightMargin: 26
                            spacing: 14
                            Repeater {
                                model: {
                                    var autoCnt = (win.fixesInfo.empty_download_dirs || []).length + (win.fixesInfo.incomplete_compatdirs || []).length + (win.fixesInfo.validate_ids || []).length
                                    var privNeeded = (reportData.privileged_fixes || []).filter(function(f) { return f.needed }).length
                                    return [
                                        { icon: "games", lbl: "Gry i manifesty", val: String((reportData.games || []).length), sub: (reportData.libraries || []).length + " bibliotek Steam", col: theme.accent },
                                        { icon: "repair", lbl: "Gotowe auto-naprawy", val: String(autoCnt), sub: "Bez hasła (kopie .bak)", col: autoCnt > 0 ? theme.warn : theme.ok },
                                        { icon: "lock", lbl: "Naprawy systemowe", val: String(privNeeded), sub: (reportData.privileged_fixes || []).length + " opcji Linux Core", col: privNeeded > 0 ? theme.fail : theme.ok },
                                        { icon: "cpu", lbl: "Pamięć RAM", val: Math.round(win.coreInfo.mem_used_pct || 0) + "%", sub: win.coreInfo.zram_active ? "ZRAM aktywny" : "Swap klasyczny", col: theme.accent2 }
                                    ]
                                }
                                delegate: Card {
                                    Layout.fillWidth: true; height: 96
                                    RowLayout {
                                        anchors.fill: parent; anchors.margins: 16; spacing: 14
                                        IconBadge { iconName: modelData.icon; tint: modelData.col; boxSize: 42; iconSize: 20 }
                                        ColumnLayout {
                                            Layout.fillWidth: true; spacing: 1
                                            Text { text: modelData.lbl; color: theme.muted; font.pixelSize: 11; elide: Text.ElideRight; Layout.fillWidth: true }
                                            Text { text: modelData.val; color: theme.text; font.bold: true; font.pixelSize: 24 }
                                            Text { text: modelData.sub; color: modelData.col; font.pixelSize: 11; elide: Text.ElideRight; Layout.fillWidth: true }
                                        }
                                    }
                                }
                            }
                        }

                        // Issues Card
                        Card {
                            Layout.fillWidth: true
                            Layout.leftMargin: 26; Layout.rightMargin: 26; Layout.bottomMargin: 24
                            implicitHeight: ovIss.implicitHeight + 36
                            ColumnLayout {
                                id: ovIss
                                anchors.fill: parent; anchors.margins: 18; spacing: 11
                                RowLayout {
                                    Layout.fillWidth: true; spacing: 10
                                    IconBadge { iconName: "alert"; tint: (reportData.cnt_fail > 0) ? theme.fail : theme.warn; boxSize: 30; iconSize: 15 }
                                    Text { text: "Najważniejsze wykryte uwagi i błędy"; color: theme.text; font.bold: true; font.pixelSize: 15; Layout.fillWidth: true }
                                    ActionBtn { iconName: "repair"; text: "Przejdź do naprawy"; height: 32; onClicked: win.currentPage = 2 }
                                }
                                Repeater {
                                    model: ((reportData.issues || []).filter(function(i) { return i.severity === "BLAD" || i.severity === "UWAGA" })).slice(0, 14)
                                    delegate: Rectangle {
                                        Layout.fillWidth: true
                                        implicitHeight: ir.implicitHeight + 18
                                        radius: 10; color: theme.cardAlt
                                        border.width: 1; border.color: theme.border
                                        RowLayout {
                                            id: ir
                                            anchors.fill: parent; anchors.margins: 9; anchors.leftMargin: 12; spacing: 12
                                            Pill { label: modelData.severity; badgeColor: win.statusColor(modelData.severity); Layout.fillWidth: false; Layout.preferredWidth: implicitWidth }
                                            ColumnLayout {
                                                Layout.fillWidth: true; spacing: 2
                                                Text { text: modelData.message; color: theme.text; font.pixelSize: 12; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                                Text { visible: Boolean(modelData.remediation); text: modelData.remediation || ""; color: theme.muted; font.pixelSize: 11; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                            }
                                            ActionBtn {
                                                visible: Boolean(modelData.appid && modelData.appid !== "480")
                                                iconName: "refresh"; text: "Zweryfikuj"; height: 30
                                                onClicked: backend.validateGame(modelData.appid)
                                            }
                                        }
                                    }
                                }
                                RowLayout {
                                    visible: ((reportData.issues || []).filter(function(i) { return i.severity === "BLAD" || i.severity === "UWAGA" })).length === 0
                                    spacing: 10
                                    IconBadge { iconName: "check"; tint: theme.ok; boxSize: 32; iconSize: 16 }
                                    Text { text: "Zero wykrytych błędów i ostrzeżeń — konfiguracja wygląda świetnie."; color: theme.ok; font.pixelSize: 13; font.bold: true }
                                }
                            }
                        }
                    }
                }

                // === 1: GRY I MANIFESTY ===
                RowLayout {
                    spacing: 0
                    ColumnLayout {
                        Layout.fillWidth: true; Layout.fillHeight: true; Layout.margins: 22; spacing: 12
                        RowLayout {
                            Layout.fillWidth: true; spacing: 8
                            Rectangle {
                                Layout.fillWidth: true; height: 38; radius: 10
                                color: theme.card; border.color: theme.border; border.width: 1
                                RowLayout {
                                    anchors.fill: parent; anchors.leftMargin: 12; anchors.rightMargin: 12; spacing: 8
                                    VecIcon { name: "search"; size: 15; color: theme.muted }
                                    TextInput {
                                        Layout.fillWidth: true
                                        color: theme.text
                                        font.pixelSize: 13
                                        clip: true
                                        onTextChanged: win.gameSearch = text
                                        Text {
                                            visible: !parent.text
                                            text: "Szukaj gry lub AppID..."
                                            color: theme.muted
                                            font.pixelSize: 13
                                        }
                                    }
                                }
                            }
                            Repeater {
                                model: [{ id: "ALL", l: "Wszystkie" }, { id: "BLAD", l: "Błędy" }, { id: "UWAGA", l: "Uwagi" }, { id: "OK", l: "OK" }, { id: "TOOLS", l: "Protony" }]
                                delegate: ActionBtn { text: modelData.l; primary: win.gameFilter === modelData.id; height: 38; onClicked: win.gameFilter = modelData.id }
                            }
                        }
                        Card {
                            Layout.fillWidth: true; Layout.fillHeight: true; clip: true
                            ListView {
                                anchors.fill: parent; anchors.margins: 8; spacing: 5; clip: true
                                model: win.filteredGames()
                                ScrollBar.vertical: ScrollBar { policy: ScrollBar.AsNeeded }
                                delegate: Rectangle {
                                    width: ListView.view.width; height: 58; radius: 10
                                    readonly property bool isSel: Boolean(win.selectedGame && win.selectedGame.appid === modelData.appid)
                                    color: isSel ? Qt.rgba(theme.accent.r, theme.accent.g, theme.accent.b, 0.16) : (gMa.containsMouse ? theme.cardAlt : "transparent")
                                    border.width: isSel ? 1 : 0; border.color: theme.accent
                                    RowLayout {
                                        anchors.fill: parent; anchors.leftMargin: 12; anchors.rightMargin: 14; spacing: 12
                                        Pill { label: modelData.status; badgeColor: win.statusColor(modelData.status); Layout.fillWidth: false; Layout.preferredWidth: implicitWidth }
                                        ColumnLayout {
                                            Layout.fillWidth: true; spacing: 2
                                            Text { text: modelData.name; color: theme.text; font.bold: true; font.pixelSize: 13; elide: Text.ElideRight; Layout.fillWidth: true }
                                            Text { text: "AppID " + modelData.appid + " · " + (modelData.state_desc || "?"); color: theme.muted; font.pixelSize: 11; elide: Text.ElideRight; Layout.fillWidth: true }
                                        }
                                        ColumnLayout {
                                            spacing: 3; Layout.preferredWidth: 106
                                            Text { Layout.alignment: Qt.AlignRight; text: win.fmtBytes(modelData.size_on_disk); color: theme.muted; font.pixelSize: 11; font.family: "monospace" }
                                            Rectangle {
                                                Layout.fillWidth: true; height: 4; radius: 2; color: theme.border
                                                Rectangle { width: parent.width * Math.min(1, (modelData.size_on_disk || 0) / win.maxGameSize()); height: parent.height; radius: 2; color: theme.accent }
                                            }
                                        }
                                    }
                                    MouseArea { id: gMa; anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor; onClicked: win.selectedGame = modelData }
                                }
                            }
                        }
                    }

                    // Slide-Over Detail Inspector
                    Rectangle {
                        visible: Boolean(win.selectedGame)
                        Layout.fillHeight: true; Layout.preferredWidth: 356
                        color: theme.sidebar
                        Rectangle { anchors.left: parent.left; anchors.top: parent.top; anchors.bottom: parent.bottom; width: 1; color: theme.border }
                        ScrollView {
                            anchors.fill: parent; contentWidth: availableWidth
                            ColumnLayout {
                                width: parent.width; spacing: 10
                                Item { height: 12 }
                                RowLayout {
                                    Layout.fillWidth: true; Layout.leftMargin: 18; Layout.rightMargin: 18; spacing: 8
                                    IconBadge { iconName: "games"; tint: theme.accent; boxSize: 34; iconSize: 17 }
                                    Text { text: win.selectedGame ? win.selectedGame.name : ""; color: theme.text; font.bold: true; font.pixelSize: 15; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                    ActionBtn { text: "✕"; height: 30; implicitWidth: 34; onClicked: win.selectedGame = null }
                                }
                                ColumnLayout {
                                    Layout.fillWidth: true; Layout.leftMargin: 18; Layout.rightMargin: 18; spacing: 8
                                    Pill { visible: Boolean(win.selectedGame); label: win.selectedGame ? win.selectedGame.status : ""; badgeColor: win.selectedGame ? win.statusColor(win.selectedGame.status) : theme.ok }
                                    Text { text: win.selectedGame ? ("AppID: " + win.selectedGame.appid + "  ·  " + win.fmtBytes(win.selectedGame.size_on_disk)) : ""; color: theme.muted; font.pixelSize: 12; font.family: "monospace" }
                                    Text { text: win.selectedGame ? ("StateFlags: " + win.selectedGame.state_desc) : ""; color: theme.text; font.pixelSize: 12; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                    Card {
                                        Layout.fillWidth: true; implicitHeight: ptCol.implicitHeight + 18; color: theme.bg
                                        ColumnLayout {
                                            id: ptCol; anchors.fill: parent; anchors.margins: 9; spacing: 6
                                            Text { text: win.selectedGame ? ("Katalog:\n" + (win.selectedGame.game_path || "-")) : ""; color: theme.muted; font.pixelSize: 11; font.family: "monospace"; wrapMode: Text.WrapAnywhere; Layout.fillWidth: true }
                                            Text { text: win.selectedGame ? ("compatdata:\n" + (win.selectedGame.compat_path || "(brak)")) : ""; color: theme.muted; font.pixelSize: 11; font.family: "monospace"; wrapMode: Text.WrapAnywhere; Layout.fillWidth: true }
                                        }
                                    }
                                    Text {
                                        visible: Boolean(win.selectedGame && win.selectedGame.issues && win.selectedGame.issues.length > 0)
                                        text: (win.selectedGame && win.selectedGame.issues) ? ("Uwagi:\n" + win.selectedGame.issues.join("\n")) : ""
                                        color: theme.warn; font.pixelSize: 11; wrapMode: Text.WordWrap; Layout.fillWidth: true
                                    }
                                    Item { height: 4 }
                                    ActionBtn { Layout.fillWidth: true; Layout.preferredWidth: 320; iconName: "refresh"; text: "Zweryfikuj w Steam"; primary: true; enabled: Boolean(!backend.busy && win.selectedGame && win.selectedGame.appid !== "480"); onClicked: backend.validateGame(win.selectedGame.appid) }
                                    ActionBtn {
                                        Layout.fillWidth: true; Layout.preferredWidth: 320; iconName: "archive"; text: "Reset prefiksu (.bak)"; danger: true
                                        enabled: Boolean(!backend.busy && win.selectedGame && win.selectedGame.appid !== "480" && win.selectedGame.compat_path)
                                        onClicked: {
                                            var gid = win.selectedGame.appid
                                            openConfirm("Reset prefiksu Proton", "AppID " + gid, "Przeniesie compatdata/" + gid + " do kopii .bak_<data>. Wymaga zamkniętego Steam.", "", false, function() { backend.resetPrefix(gid) })
                                        }
                                    }
                                    ActionBtn { Layout.fillWidth: true; Layout.preferredWidth: 320; iconName: "folder"; text: "Otwórz folder gry"; enabled: Boolean(win.selectedGame && win.selectedGame.game_path); onClicked: backend.openFolder(win.selectedGame.game_path) }
                                }
                                Item { height: 14 }
                            }
                        }
                    }
                }

                // === 2: AUTO-NAPRAWA (COMPLETELY REDESIGNED!) ===
                ScrollView {
                    clip: true; contentWidth: availableWidth
                    ColumnLayout {
                        width: parent.width; spacing: 16
                        Item { height: 8 }

                        // Section A: Safe Repairs as Sleek Icon Toggle Tiles
                        Card {
                            Layout.fillWidth: true; Layout.leftMargin: 26; Layout.rightMargin: 26
                            implicitHeight: ufCol.implicitHeight + 36
                            ColumnLayout {
                                id: ufCol
                                anchors.fill: parent; anchors.margins: 18; spacing: 12
                                RowLayout {
                                    Layout.fillWidth: true; spacing: 12
                                    IconBadge { iconName: "shield"; tint: theme.ok; boxSize: 36; iconSize: 18 }
                                    ColumnLayout {
                                        Layout.fillWidth: true; spacing: 1
                                        Text { text: "A. Bezpieczne naprawy użytkownika"; color: theme.text; font.bold: true; font.pixelSize: 15 }
                                        Text { text: "Odwracalne operacje bez hasła administratora (zapisy gier i AppID 480 są chronione)"; color: theme.muted; font.pixelSize: 12 }
                                    }
                                }

                                GridLayout {
                                    Layout.fillWidth: true
                                    columns: 2
                                    rowSpacing: 10
                                    columnSpacing: 10

                                    RepairTile {
                                        iconName: "trash"; tint: theme.accent
                                        title: "Puste katalogi downloading/"
                                        subtitle: "Bezpieczne rmdir przy zamkniętym Steam"
                                        count: (win.fixesInfo.empty_download_dirs || []).length
                                        checked: win.fixDl; onToggled: function(v) { win.fixDl = v }
                                    }
                                    RepairTile {
                                        iconName: "archive"; tint: theme.warn
                                        title: "Niepełne prefiksy compatdata/"
                                        subtitle: "Kopia zapasowa .bak_<data> (bez 480)"
                                        count: (win.fixesInfo.incomplete_compatdirs || []).length
                                        checked: win.fixCompat; onToggled: function(v) { win.fixCompat = v }
                                    }
                                    RepairTile {
                                        iconName: "refresh"; tint: theme.ok
                                        title: "Weryfikacja plików w Steam"
                                        subtitle: "Oficjalna kolejka steam://validate/<ID>"
                                        count: (win.fixesInfo.validate_ids || []).length
                                        checked: win.fixValidate; onToggled: function(v) { win.fixValidate = v }
                                    }
                                    RepairTile {
                                        iconName: "hard-drive"; tint: theme.info
                                        title: "Odświeżenie cache Steam"
                                        subtitle: "htmlcache, httpcache, appinfo.vdf -> .bak"
                                        checked: win.fixCache; onToggled: function(v) { win.fixCache = v }
                                    }
                                    RepairTile {
                                        Layout.columnSpan: 2
                                        iconName: "book"; tint: theme.accent2
                                        title: "Archiwizacja logów ~/steam-*.log"
                                        subtitle: "Przenosi stare logi PROTON_LOG=1 do archiwum w ~/.local/state/kscheck/"
                                        count: (win.envInfo.proton_logs || []).length
                                        checked: win.fixLogs; onToggled: function(v) { win.fixLogs = v }
                                    }
                                }

                                RowLayout {
                                    Layout.fillWidth: true; spacing: 10; Layout.topMargin: 4
                                    ActionBtn { iconName: "sparkle"; text: backend.dryRun ? "Symuluj wybrane naprawy" : "Wykonaj wybrane naprawy"; primary: true; enabled: !backend.busy; onClicked: backend.runFixAll(win.fixDl, win.fixCompat, win.fixValidate, win.fixCache, win.fixLogs) }
                                    ActionBtn { iconName: "shield"; text: backend.dryRun ? "Wyłącz DRY-RUN" : "Włącz DRY-RUN"; onClicked: backend.setDryRun(!backend.dryRun) }
                                    Item { Layout.fillWidth: true }
                                    Text { text: backend.dryRun ? "Tryb bezpiecznego podglądu" : "Zmiany tworzą kopie .bak"; color: theme.muted; font.pixelSize: 11 }
                                }
                                Rectangle { Layout.fillWidth: true; height: 1; color: theme.border; Layout.topMargin: 4; Layout.bottomMargin: 2 }
                                RowLayout {
                                    Layout.fillWidth: true; spacing: 8
                                    Text { text: "Szybkie akcje:"; color: theme.muted; font.pixelSize: 11; font.bold: true }
                                    ActionBtn {
                                        iconName: "refresh"; text: "Napraw Runtime + Redist"; height: 32; enabled: !backend.busy
                                        onClicked: openConfirm("Weryfikacja Runtime + Redist", "Oficjalne pakiety Steam", "Kolejkuje weryfikację Steamworks Redistributables (228980) oraz zainstalowanych Steam Linux Runtime (scout / soldier / sniper / 4.0).", "", false, function() { backend.repairRuntimes() })
                                    }
                                    ActionBtn {
                                        iconName: "sparkle"; text: "Odśwież shadercache"; height: 32; enabled: !backend.busy
                                        onClicked: win.confirmFixAction("clean_shaders", "Odśwież shadercache", "")
                                    }
                                    ActionBtn {
                                        iconName: "alert"; text: "Zakończ wiszące Wine/Proton"; height: 32; enabled: !backend.busy
                                        onClicked: win.confirmFixAction("stop_hung", "Zakończ wiszące procesy Wine/Proton", "")
                                    }
                                    Item { Layout.fillWidth: true }
                                }
                            }
                        }

                        // Section B: Linux Core / Polkit
                        Card {
                            Layout.fillWidth: true; Layout.leftMargin: 26; Layout.rightMargin: 26
                            implicitHeight: pfCol.implicitHeight + 36
                            ColumnLayout {
                                id: pfCol
                                anchors.fill: parent; anchors.margins: 18; spacing: 12
                                RowLayout {
                                    Layout.fillWidth: true; spacing: 12
                                    IconBadge { iconName: "lock"; tint: theme.warn; boxSize: 36; iconSize: 18 }
                                    ColumnLayout {
                                        Layout.fillWidth: true; spacing: 1
                                        Text { text: "B. Linux Core i uprawnienia systemowe (Polkit)"; color: theme.text; font.bold: true; font.pixelSize: 15 }
                                        Text { text: "Aplikacja nigdy nie działa jako root — podnosi uprawnienia pojedynczo przez natywne okno pkexec."; color: theme.muted; font.pixelSize: 12 }
                                    }
                                    ActionBtn {
                                        iconName: "lock"; text: "Wykonaj zalecane"
                                        enabled: Boolean(!backend.busy && (reportData.privileged_fixes || []).some(function(f) { return f.needed }))
                                        onClicked: openConfirm("Autoryzacja Polkit (Root)", "Wszystkie zalecane naprawy systemowe", "System wyświetli bezpieczne okno hasła administratora dla każdej zalecanej operacji.", "", true, function() { backend.runAllNeededPrivFixes() })
                                    }
                                }

                                Rectangle {
                                    visible: (reportData.privileged_fixes || []).length === 0
                                    Layout.fillWidth: true; height: 52; radius: 10
                                    color: Qt.rgba(theme.ok.r, theme.ok.g, theme.ok.b, 0.08)
                                    border.width: 1; border.color: Qt.rgba(theme.ok.r, theme.ok.g, theme.ok.b, 0.3)
                                    RowLayout {
                                        anchors.fill: parent; anchors.leftMargin: 14; anchors.rightMargin: 14; spacing: 10
                                        VecIcon { name: "check"; size: 18; color: theme.ok }
                                        Text { text: "Linux Core jest w pełni zoptymalizowany — brak zalecanych ani opcjonalnych napraw."; color: theme.ok; font.bold: true; font.pixelSize: 12; Layout.fillWidth: true }
                                    }
                                }

                                Repeater {
                                    model: reportData.privileged_fixes || []
                                    delegate: Rectangle {
                                        Layout.fillWidth: true; implicitHeight: pfr.implicitHeight + 20; radius: 11; color: theme.cardAlt
                                        border.width: 1; border.color: modelData.needed ? Qt.rgba(theme.warn.r, theme.warn.g, theme.warn.b, 0.45) : theme.border
                                        RowLayout {
                                            id: pfr
                                            anchors.fill: parent; anchors.margins: 10; anchors.leftMargin: 14; spacing: 12
                                            ColumnLayout {
                                                Layout.fillWidth: true; spacing: 4
                                                RowLayout {
                                                    spacing: 7
                                                    Pill { label: modelData.needed ? "ZALECANE" : "OPCJONALNE"; badgeColor: modelData.needed ? theme.warn : theme.info }
                                                    Pill { label: modelData.category || "SYSTEM"; badgeColor: win.catColor(modelData.category) }
                                                    Pill { visible: Boolean(modelData.current && modelData.target); label: (modelData.current || "") + " → " + (modelData.target || ""); badgeColor: theme.accent2 }
                                                }
                                                Text { text: modelData.title; color: theme.text; font.bold: true; font.pixelSize: 13 }
                                                Text { text: modelData.reason; color: theme.muted; font.pixelSize: 11; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                                Rectangle {
                                                    Layout.fillWidth: true; implicitHeight: pcv.implicitHeight + 10; radius: 6; color: theme.bg
                                                    Text { id: pcv; anchors.fill: parent; anchors.margins: 5; text: modelData.preview; color: theme.accent; font.family: "monospace"; font.pixelSize: 11; wrapMode: Text.WrapAnywhere }
                                                }
                                            }
                                            ActionBtn {
                                                iconName: "lock"; text: "Autoryzuj"
                                                enabled: !backend.busy
                                                onClicked: openConfirm(modelData.title, "Wymaga uprawnień root (Polkit / pkexec)", modelData.reason, modelData.preview, true, function() { backend.runPrivilegedFixById(modelData.id) })
                                            }
                                        }
                                    }
                                }
                            }
                        }

                        // Live Activity Console
                        Card {
                            Layout.fillWidth: true; Layout.leftMargin: 26; Layout.rightMargin: 26; Layout.bottomMargin: 24
                            height: 220
                            ColumnLayout {
                                anchors.fill: parent; anchors.margins: 16; spacing: 10
                                RowLayout {
                                    Layout.fillWidth: true; spacing: 10
                                    IconBadge { iconName: "terminal"; tint: theme.accent2; boxSize: 30; iconSize: 15 }
                                    Text { text: "Dziennik operacji na żywo"; color: theme.text; font.bold: true; font.pixelSize: 14; Layout.fillWidth: true }
                                    ActionBtn { iconName: "trash"; text: "Wyczyść"; height: 30; onClicked: win.activityLog = [] }
                                }
                                Rectangle {
                                    Layout.fillWidth: true; Layout.fillHeight: true; radius: 9; color: theme.bg; border.width: 1; border.color: theme.border
                                    ListView {
                                        anchors.fill: parent; anchors.margins: 10; spacing: 4; clip: true
                                        model: win.activityLog
                                        onCountChanged: positionViewAtEnd()
                                        ScrollBar.vertical: ScrollBar { policy: ScrollBar.AsNeeded }
                                        delegate: RowLayout {
                                            width: ListView.view.width; spacing: 8
                                            Text { text: modelData.ts; color: theme.muted; font.family: "monospace"; font.pixelSize: 11 }
                                            Text { text: "[" + modelData.sev + "]"; color: win.statusColor(modelData.sev); font.family: "monospace"; font.bold: true; font.pixelSize: 11; Layout.preferredWidth: 58 }
                                            Text { text: modelData.msg; color: theme.text; font.family: "monospace"; font.pixelSize: 11; wrapMode: Text.WrapAnywhere; Layout.fillWidth: true }
                                        }
                                    }
                                }
                            }
                        }
                    }
                }

                // === 3: LINUX CORE ===
                ScrollView {
                    clip: true; contentWidth: availableWidth
                    ColumnLayout {
                        width: parent.width; spacing: 16
                        Item { height: 8 }
                        GridLayout {
                            Layout.fillWidth: true; Layout.leftMargin: 26; Layout.rightMargin: 26
                            columns: 2; rowSpacing: 14; columnSpacing: 14

                            Card {
                                Layout.fillWidth: true; implicitHeight: cpuCol.implicitHeight + 32
                                ColumnLayout {
                                    id: cpuCol; anchors.fill: parent; anchors.margins: 16; spacing: 7
                                    RowLayout { spacing: 10
                                        IconBadge { iconName: "cpu"; tint: theme.accent; boxSize: 32; iconSize: 16 }
                                        Pill { label: "CPU & SCHEDULER"; badgeColor: theme.accent }
                                    }
                                    Text { text: win.coreInfo.cpu_model || "Procesor"; color: theme.text; font.bold: true; font.pixelSize: 14; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                    Text { text: "Wątki: " + (win.coreInfo.cpu_threads || "?") + "  ·  Governor: " + (win.coreInfo.cpu_governor || "?") + "  ·  Uptime: " + (win.coreInfo.uptime_human || "?"); color: theme.muted; font.pixelSize: 12 }
                                    Text { text: "ISA: SSE4.2=" + (win.coreInfo.has_sse42 ? "TAK" : "NIE") + " · AVX=" + (win.coreInfo.has_avx ? "TAK" : "NIE") + " · AVX2=" + (win.coreInfo.has_avx2 ? "TAK" : "NIE"); color: theme.muted; font.pixelSize: 11; font.family: "monospace" }
                                    Text { text: "sched_ext: " + (win.coreInfo.sched_ext_state || "nieaktywny") + (win.coreInfo.sched_ext_ops ? (" (" + win.coreInfo.sched_ext_ops + ")") : ""); color: theme.accent2; font.pixelSize: 12; font.family: "monospace" }
                                }
                            }

                            Card {
                                Layout.fillWidth: true; implicitHeight: ramCol.implicitHeight + 32
                                ColumnLayout {
                                    id: ramCol; anchors.fill: parent; anchors.margins: 16; spacing: 7
                                    RowLayout { spacing: 10
                                        IconBadge { iconName: "hard-drive"; tint: theme.accent2; boxSize: 32; iconSize: 16 }
                                        Pill { label: "RAM / SWAP / ZRAM"; badgeColor: theme.accent2 }
                                    }
                                    Text { text: win.fmtBytes((win.coreInfo.mem_total_bytes || 0) - (win.coreInfo.mem_avail_bytes || 0)) + " / " + win.fmtBytes(win.coreInfo.mem_total_bytes || 0) + " (" + Math.round(win.coreInfo.mem_used_pct || 0) + "%)"; color: theme.text; font.bold: true; font.pixelSize: 14 }
                                    Rectangle {
                                        Layout.fillWidth: true; height: 8; radius: 4; color: theme.border
                                        Rectangle { width: parent.width * Math.min(1, (win.coreInfo.mem_used_pct || 0) / 100); height: parent.height; radius: 4; color: theme.accent2 }
                                    }
                                    Text { text: "Swap: " + win.fmtBytes(win.coreInfo.swap_total_bytes || 0) + "  ·  ZRAM: " + (win.coreInfo.zram_active ? "TAK" : "NIE") + "  ·  swappiness: " + (win.coreInfo.swappiness !== undefined && win.coreInfo.swappiness !== null ? win.coreInfo.swappiness : "?"); color: theme.muted; font.pixelSize: 12 }
                                }
                            }

                            Card {
                                Layout.fillWidth: true; implicitHeight: gpuCol.implicitHeight + 32
                                ColumnLayout {
                                    id: gpuCol; anchors.fill: parent; anchors.margins: 16; spacing: 7
                                    RowLayout {
                                        Layout.fillWidth: true; spacing: 10
                                        IconBadge { iconName: "activity"; tint: theme.ok; boxSize: 32; iconSize: 16 }
                                        Pill { label: "GPU, WAYLAND & POLKIT"; badgeColor: theme.ok }
                                        Item { Layout.fillWidth: true }
                                        ActionBtn { iconName: "sparkle"; text: "Obejścia GPU / CPU"; height: 28; onClicked: { win.diagSubTab = 2; win.currentPage = 5 } }
                                    }
                                    Repeater {
                                        model: win.coreInfo.gpus || []
                                        delegate: Text { text: modelData.card + ": " + modelData.vendor + " (" + (modelData.driver || "?") + (modelData.vram_bytes ? (", " + win.fmtBytes(modelData.vram_bytes) + " VRAM") : "") + ")"; color: theme.text; font.bold: true; font.pixelSize: 12 }
                                    }
                                    Text { text: "Vulkan ICD: " + ((win.envInfo.vulkan_icds || []).length) + "  ·  /dev/dri rw: " + (win.envInfo.dri_rw_ok ? "OK" : "BRAK") + "  ·  XWayland: " + (win.envInfo.xwayland_present ? "OK" : "BRAK"); color: theme.muted; font.pixelSize: 12 }
                                    Text { text: "Audio: " + (win.envInfo.audio_server || "brak") + "  ·  Polkit: " + (win.coreInfo.polkit_agent || "brak agenta"); color: theme.accent; font.pixelSize: 12; font.family: "monospace"; Layout.fillWidth: true; elide: Text.ElideRight }
                                }
                            }

                            Card {
                                Layout.fillWidth: true; implicitHeight: sysCol.implicitHeight + 32
                                ColumnLayout {
                                    id: sysCol; anchors.fill: parent; anchors.margins: 16; spacing: 6
                                    RowLayout { spacing: 10
                                        IconBadge { iconName: "shield"; tint: theme.warn; boxSize: 32; iconSize: 16 }
                                        Pill { label: "PARAMETRY JĄDRA"; badgeColor: theme.warn }
                                    }
                                    Text { text: "vm.max_map_count = " + (win.coreInfo.max_map_count !== null && win.coreInfo.max_map_count !== undefined ? win.coreInfo.max_map_count : "?"); color: theme.text; font.family: "monospace"; font.pixelSize: 12 }
                                    Text { text: "split_lock_mitigate = " + (win.coreInfo.split_lock_mitigate !== null && win.coreInfo.split_lock_mitigate !== undefined ? win.coreInfo.split_lock_mitigate : "?"); color: theme.text; font.family: "monospace"; font.pixelSize: 12 }
                                    Text { text: "inotify.max_user_watches = " + (win.coreInfo.inotify_max_watches !== null && win.coreInfo.inotify_max_watches !== undefined ? win.coreInfo.inotify_max_watches : "?"); color: theme.text; font.family: "monospace"; font.pixelSize: 12 }
                                    Text { text: "userns_clone = " + (win.coreInfo.userns_clone !== null && win.coreInfo.userns_clone !== undefined ? win.coreInfo.userns_clone : "domyślnie") + "  ·  THP = " + (win.coreInfo.transparent_hugepage || "?"); color: theme.text; font.family: "monospace"; font.pixelSize: 12 }
                                    Text { text: "nofile hard = " + (win.coreInfo.nofile_unlimited ? "unlimited" : (win.coreInfo.nofile_hard || "?")) + "  ·  fstrim.timer = " + (win.coreInfo.fstrim_timer_active || "?"); color: theme.text; font.family: "monospace"; font.pixelSize: 12 }
                                }
                            }
                        }

                        Card {
                            visible: Boolean(win.fixesInfo.orphan_compatdirs && win.fixesInfo.orphan_compatdirs.length > 0)
                            Layout.fillWidth: true; Layout.leftMargin: 26; Layout.rightMargin: 26
                            implicitHeight: orpCol.implicitHeight + 32
                            ColumnLayout {
                                id: orpCol; anchors.fill: parent; anchors.margins: 16; spacing: 8
                                RowLayout {
                                    Layout.fillWidth: true; spacing: 10
                                    IconBadge { iconName: "archive"; tint: theme.warn; boxSize: 32; iconSize: 16 }
                                    Text { text: "Osierocone prefiksy compatdata/ (" + ((win.fixesInfo.orphan_compatdirs || []).length) + ")"; color: theme.text; font.bold: true; font.pixelSize: 14; Layout.fillWidth: true }
                                    ActionBtn {
                                        iconName: "archive"; text: "Archiwizuj (.bak)"; enabled: !backend.busy
                                        onClicked: openConfirm("Archiwizuj osierocone prefiksy", "Kopia zapasowa .bak_<data>", "Przeniesie prefiksy po odinstalowanych grach do kopii .bak_<data> (przy zamkniętym Steam). AppID 480 jest pomijany.", "", false, function() { backend.archiveOrphans() })
                                    }
                                }
                                Repeater {
                                    model: (win.fixesInfo.orphan_compatdirs || []).slice(0, 8)
                                    delegate: Text { text: "• AppID " + modelData.appid + "  (" + win.fmtBytes(modelData.size_bytes) + ")  —  " + modelData.path; color: theme.muted; font.family: "monospace"; font.pixelSize: 11; elide: Text.ElideMiddle; Layout.fillWidth: true }
                                }
                            }
                        }

                        Card {
                            Layout.fillWidth: true; Layout.leftMargin: 26; Layout.rightMargin: 26; Layout.bottomMargin: 24
                            implicitHeight: klCol.implicitHeight + 32
                            ColumnLayout {
                                id: klCol; anchors.fill: parent; anchors.margins: 16; spacing: 10
                                RowLayout {
                                    Layout.fillWidth: true; spacing: 10
                                    IconBadge { iconName: "terminal"; tint: theme.accent; boxSize: 32; iconSize: 16 }
                                    Text { text: "Błędy jądra i GPU (journalctl -k -b)"; color: theme.text; font.bold: true; font.pixelSize: 14; Layout.fillWidth: true }
                                    ActionBtn { iconName: "refresh"; text: "Załaduj logi jądra"; enabled: !backend.busy; onClicked: backend.loadKernelLogs() }
                                }
                                Rectangle {
                                    Layout.fillWidth: true; height: 185; radius: 9; color: theme.bg; border.color: theme.border; border.width: 1
                                    ScrollView {
                                        anchors.fill: parent; anchors.margins: 10; clip: true
                                        TextArea { readOnly: true; text: win.kernelLogText; color: theme.text; font.family: "monospace"; font.pixelSize: 11; wrapMode: Text.WrapAnywhere; background: Rectangle { color: "transparent" } }
                                    }
                                }
                            }
                        }
                    }
                }

                // === 4: TESTY NA ŻYWO ===
                ScrollView {
                    clip: true; contentWidth: availableWidth
                    ColumnLayout {
                        width: parent.width; spacing: 16
                        Item { height: 8 }
                        RowLayout {
                            Layout.fillWidth: true; Layout.leftMargin: 26; Layout.rightMargin: 26; spacing: 12
                            Text { text: "Równoległe testy Go: Vulkan, OpenGL, zapis bibliotek, GPU, Wayland/Audio/Polkit, limity, TLS i sieć Steam."; color: theme.muted; font.pixelSize: 13; Layout.fillWidth: true }
                            ActionBtn { iconName: "activity"; text: "Uruchom testy"; primary: true; enabled: !backend.busy; onClicked: backend.runAllTests() }
                        }
                        GridLayout {
                            Layout.fillWidth: true; Layout.leftMargin: 26; Layout.rightMargin: 26; Layout.bottomMargin: 24
                            columns: 2; rowSpacing: 14; columnSpacing: 14
                            Repeater {
                                model: testResults
                                delegate: Card {
                                    Layout.fillWidth: true; implicitHeight: tCol.implicitHeight + 30
                                    ColumnLayout {
                                        id: tCol; anchors.fill: parent; anchors.margins: 15; spacing: 7
                                        RowLayout {
                                            Layout.fillWidth: true; spacing: 8
                                            IconBadge { iconName: modelData.status === "OK" ? "check" : (modelData.status === "BLAD" ? "alert" : "activity"); tint: win.statusColor(modelData.status); boxSize: 30; iconSize: 15 }
                                            Text { text: modelData.name; color: theme.text; font.bold: true; font.pixelSize: 13; Layout.fillWidth: true; elide: Text.ElideRight }
                                            Pill { iconName: "zap"; label: (modelData.duration_ms || 0) + " ms"; badgeColor: theme.accent2 }
                                            Pill { label: modelData.status; badgeColor: win.statusColor(modelData.status) }
                                        }
                                        Text { text: modelData.summary; color: theme.accent; font.bold: true; font.pixelSize: 12; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                        Rectangle {
                                            Layout.fillWidth: true; implicitHeight: td.implicitHeight + 12; radius: 7; color: theme.bg
                                            Text { id: td; anchors.fill: parent; anchors.margins: 6; text: modelData.details; color: theme.muted; font.family: "monospace"; font.pixelSize: 11; wrapMode: Text.WrapAnywhere }
                                        }
                                    }
                                }
                            }
                        }
                        Card {
                            visible: testResults.length === 0
                            Layout.fillWidth: true; Layout.leftMargin: 26; Layout.rightMargin: 26
                            height: 110
                            RowLayout {
                                anchors.centerIn: parent; spacing: 14
                                IconBadge { iconName: "activity"; tint: theme.accent; boxSize: 44; iconSize: 22 }
                                ColumnLayout {
                                    spacing: 2
                                    Text { text: "Testy jeszcze nie zostały uruchomione"; color: theme.text; font.bold: true; font.pixelSize: 14 }
                                    Text { text: "Kliknij „Uruchom testy”, aby sprawdzić GPU, dyski, Wayland i sieć Steam w kilkadziesiąt ms."; color: theme.muted; font.pixelSize: 12 }
                                }
                            }
                        }
                    }
                }

                // === 5: DIAGNOZA BŁĘDÓW & MISSING .EXE ===
                ScrollView {
                    clip: true; contentWidth: availableWidth
                    ColumnLayout {
                        width: parent.width; spacing: 16
                        Item { height: 8 }

                        // Sub-tab switch + engine stats pill
                        RowLayout {
                            Layout.fillWidth: true; Layout.leftMargin: 26; Layout.rightMargin: 26; spacing: 8
                            ActionBtn { iconName: "sparkle"; text: "Analizator błędów"; primary: win.diagSubTab === 0; onClicked: win.diagSubTab = 0 }
                            ActionBtn { iconName: "search-file"; text: "Brak .exe"; primary: win.diagSubTab === 1; onClicked: win.diagSubTab = 1 }
                            ActionBtn { iconName: "cpu"; text: "Obejścia GPU / CPU"; primary: win.diagSubTab === 2; onClicked: win.diagSubTab = 2 }
                            Item { Layout.fillWidth: true }
                            Pill {
                                visible: Boolean(reportData.errdb_stats && reportData.errdb_stats.curated_rules)
                                iconName: "zap"
                                label: ((reportData.errdb_stats && reportData.errdb_stats.curated_rules) || 0) + " reguł · " + ((reportData.errdb_stats && reportData.errdb_stats.decoder_families) || 9) + " dekoderów"
                                badgeColor: theme.accent2
                            }
                        }

                        // Sub-tab 0: Universal Error / Code Analyzer + Auto Log Scanner
                        ColumnLayout {
                            visible: win.diagSubTab === 0
                            Layout.fillWidth: true; spacing: 16

                            Card {
                                Layout.fillWidth: true; Layout.leftMargin: 26; Layout.rightMargin: 26
                                implicitHeight: daCol.implicitHeight + 36
                                ColumnLayout {
                                    id: daCol; anchors.fill: parent; anchors.margins: 18; spacing: 12
                                    RowLayout {
                                        Layout.fillWidth: true; spacing: 12
                                        IconBadge { iconName: "sparkle"; tint: theme.accent; boxSize: 36; iconSize: 18 }
                                        ColumnLayout {
                                            Layout.fillWidth: true; spacing: 1
                                            Text { text: "Analizator błędów Steam / Proton / GPU / Linux"; color: theme.text; font.bold: true; font.pixelSize: 15; Layout.fillWidth: true }
                                            Text { text: "Wklej kod błędu lub fragment logu — dekoduje dowolny 32-bit HRESULT/DXGI/D3D/NTSTATUS, VkResult, EResult (1–127), sygnały POSIX, errno, HTTP oraz brakujące .dll/.so."; color: theme.muted; font.pixelSize: 12; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                        }
                                    }

                                    Rectangle {
                                        Layout.fillWidth: true; height: 96; radius: 10
                                        color: theme.bg; border.color: theme.border; border.width: 1
                                        ScrollView {
                                            anchors.fill: parent; anchors.margins: 8; clip: true
                                            TextArea {
                                                id: diagInp
                                                color: theme.text; font.family: "monospace"; font.pixelSize: 12
                                                wrapMode: Text.WrapAnywhere
                                                placeholderText: "np. Application load error V:0000065432, 0x887A0005, 0xc000007b, VK_ERROR_DEVICE_LOST, EResult 84, EMFILE..."
                                                placeholderTextColor: theme.muted
                                                background: Rectangle { color: "transparent" }
                                            }
                                        }
                                    }

                                    RowLayout {
                                        Layout.fillWidth: true; spacing: 8
                                        Repeater {
                                            model: ["V:0000065432", "0x887A0005", "0xc000007b", "VK_ERROR_DEVICE_LOST", "EMFILE", "bwrap: namespace"]
                                            delegate: Rectangle {
                                                height: 28; radius: 8
                                                implicitWidth: exLbl.implicitWidth + 18
                                                color: exMa.containsMouse ? theme.cardAlt : theme.bg
                                                border.width: 1; border.color: exMa.containsMouse ? theme.accent : theme.border
                                                Text { id: exLbl; anchors.centerIn: parent; text: modelData; color: theme.muted; font.family: "monospace"; font.pixelSize: 11 }
                                                MouseArea {
                                                    id: exMa; anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor
                                                    onClicked: {
                                                        var q = modelData === "V:0000065432" ? "Application load error V:0000065432" : modelData
                                                        diagInp.text = q
                                                        backend.diagnoseError(q)
                                                    }
                                                }
                                            }
                                        }
                                        Item { Layout.fillWidth: true }
                                        ActionBtn { iconName: "trash"; text: "Wyczyść"; height: 36; onClicked: { diagInp.text = ""; win.diagResult = ({ matches: [], stats: {} }) } }
                                        ActionBtn { iconName: "search"; text: "Analizuj"; primary: true; height: 36; enabled: !backend.busy; onClicked: backend.diagnoseError(diagInp.text) }
                                    }
                                }
                            }

                            // Manual diagnosis results
                            Card {
                                visible: Boolean(win.diagResult && win.diagResult.matches && win.diagResult.matches.length > 0)
                                Layout.fillWidth: true; Layout.leftMargin: 26; Layout.rightMargin: 26
                                implicitHeight: drCol.implicitHeight + 36
                                ColumnLayout {
                                    id: drCol; anchors.fill: parent; anchors.margins: 18; spacing: 11
                                    RowLayout {
                                        Layout.fillWidth: true; spacing: 10
                                        IconBadge { iconName: "check"; tint: theme.accent; boxSize: 30; iconSize: 15 }
                                        Text { text: "Wynik analizy (" + ((win.diagResult.matches || []).length) + ")"; color: theme.text; font.bold: true; font.pixelSize: 15; Layout.fillWidth: true }
                                    }
                                    Repeater {
                                        model: (win.diagResult && win.diagResult.matches) ? win.diagResult.matches : []
                                        delegate: Rectangle {
                                            Layout.fillWidth: true; implicitHeight: dmRow.implicitHeight + 22; radius: 11; color: theme.cardAlt
                                            border.width: 1; border.color: Qt.rgba(win.statusColor(modelData.severity).r, win.statusColor(modelData.severity).g, win.statusColor(modelData.severity).b, 0.38)
                                            RowLayout {
                                                id: dmRow; anchors.fill: parent; anchors.margins: 11; spacing: 12
                                                ColumnLayout {
                                                    Layout.fillWidth: true; spacing: 4
                                                    RowLayout {
                                                        spacing: 7
                                                        Pill { label: modelData.severity; badgeColor: win.statusColor(modelData.severity) }
                                                        Pill { label: modelData.category || "System"; badgeColor: theme.accent2 }
                                                        Pill { visible: Boolean(modelData.count > 1); label: "x" + modelData.count; badgeColor: theme.muted }
                                                    }
                                                    Text { text: modelData.title; color: theme.text; font.bold: true; font.pixelSize: 13; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                                    Text { text: modelData.cause; color: theme.muted; font.pixelSize: 12; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                                    Repeater {
                                                        model: modelData.fix_steps || []
                                                        delegate: Text { text: "• " + modelData; color: theme.text; font.pixelSize: 11; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                                    }
                                                }
                                                ActionBtn {
                                                    visible: Boolean(modelData.fix_action_id)
                                                    iconName: modelData.fix_action_id && modelData.fix_action_id.indexOf("priv:") === 0 ? "lock" : "repair"
                                                    text: modelData.fix_label || "Napraw"
                                                    primary: true; enabled: !backend.busy
                                                    onClicked: win.confirmFixAction(modelData.fix_action_id, modelData.fix_label, modelData.appid)
                                                }
                                            }
                                        }
                                    }
                                }
                            }

                            // Auto-detected log matches from reportData.log_matches
                            Card {
                                Layout.fillWidth: true; Layout.leftMargin: 26; Layout.rightMargin: 26; Layout.bottomMargin: 24
                                implicitHeight: lmCol.implicitHeight + 36
                                ColumnLayout {
                                    id: lmCol; anchors.fill: parent; anchors.margins: 18; spacing: 11
                                    RowLayout {
                                        Layout.fillWidth: true; spacing: 10
                                        IconBadge { iconName: "terminal"; tint: (reportData.log_matches && reportData.log_matches.length > 0) ? theme.warn : theme.ok; boxSize: 30; iconSize: 15 }
                                        ColumnLayout {
                                            Layout.fillWidth: true; spacing: 1
                                            Text { text: "Automatycznie wykryte w logach Steam / Proton (" + ((reportData.log_matches || []).length) + ")"; color: theme.text; font.bold: true; font.pixelSize: 15; Layout.fillWidth: true }
                                            Text { text: "Tylko oficjalne logi (content_log, compat_log, console_log, shader_log, ~/steam-*.log) — wrażliwe linie są automatycznie ukrywane."; color: theme.muted; font.pixelSize: 11; Layout.fillWidth: true }
                                        }
                                        ActionBtn { iconName: "refresh"; text: "Przeskanuj"; height: 32; enabled: !backend.busy; onClicked: backend.scan() }
                                    }

                                    Rectangle {
                                        visible: !reportData.log_matches || reportData.log_matches.length === 0
                                        Layout.fillWidth: true; height: 50; radius: 10
                                        color: Qt.rgba(theme.ok.r, theme.ok.g, theme.ok.b, 0.08)
                                        border.width: 1; border.color: Qt.rgba(theme.ok.r, theme.ok.g, theme.ok.b, 0.28)
                                        RowLayout {
                                            anchors.fill: parent; anchors.leftMargin: 14; anchors.rightMargin: 14; spacing: 10
                                            VecIcon { name: "check"; size: 17; color: theme.ok }
                                            Text { text: "Nie wykryto znanych sygnatur błędów w bieżących logach Steam i Proton."; color: theme.ok; font.bold: true; font.pixelSize: 12; Layout.fillWidth: true }
                                        }
                                    }

                                    Repeater {
                                        model: (reportData.log_matches || []).slice(0, 15)
                                        delegate: Rectangle {
                                            Layout.fillWidth: true; implicitHeight: arRow.implicitHeight + 20; radius: 10; color: theme.cardAlt
                                            border.width: 1; border.color: theme.border
                                            RowLayout {
                                                id: arRow; anchors.fill: parent; anchors.margins: 10; spacing: 12
                                                ColumnLayout {
                                                    Layout.fillWidth: true; spacing: 3
                                                    RowLayout {
                                                        spacing: 6
                                                        Pill { label: modelData.severity; badgeColor: win.statusColor(modelData.severity) }
                                                        Pill { label: modelData.source || "log"; badgeColor: theme.info }
                                                        Pill { visible: Boolean(modelData.count > 1); label: "x" + modelData.count; badgeColor: theme.muted }
                                                        Pill { visible: Boolean(modelData.appid); label: "AppID " + (modelData.appid || ""); badgeColor: theme.accent2 }
                                                    }
                                                    Text { text: modelData.title; color: theme.text; font.bold: true; font.pixelSize: 12; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                                    Text { text: modelData.cause; color: theme.muted; font.pixelSize: 11; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                                    Text { visible: Boolean(modelData.snippet); text: modelData.snippet || ""; color: theme.muted; font.family: "monospace"; font.pixelSize: 10; elide: Text.ElideRight; Layout.fillWidth: true }
                                                }
                                                ActionBtn {
                                                    visible: Boolean(modelData.fix_action_id)
                                                    iconName: modelData.fix_action_id && modelData.fix_action_id.indexOf("priv:") === 0 ? "lock" : "repair"
                                                    text: modelData.fix_label || "Napraw"
                                                    height: 32; enabled: !backend.busy
                                                    onClicked: win.confirmFixAction(modelData.fix_action_id, modelData.fix_label, modelData.appid)
                                                }
                                            }
                                        }
                                    }
                                }
                            }
                        }

                        // Sub-tab 1: Missing game executable
                        ColumnLayout {
                            visible: win.diagSubTab === 1
                            Layout.fillWidth: true; spacing: 16

                            Card {
                                Layout.fillWidth: true; Layout.leftMargin: 26; Layout.rightMargin: 26
                                implicitHeight: exC.implicitHeight + 36
                                ColumnLayout {
                                    id: exC; anchors.fill: parent; anchors.margins: 18; spacing: 12
                                    RowLayout {
                                        spacing: 12
                                        IconBadge { iconName: "search-file"; tint: theme.accent; boxSize: 36; iconSize: 18 }
                                        ColumnLayout {
                                            Layout.fillWidth: true; spacing: 1
                                            Text { text: "Diagnostyka „Missing game executable”"; color: theme.text; font.bold: true; font.pixelSize: 15 }
                                            Text { text: "Wykrywa różnice wielkości liter na ext4/btrfs, wstrzymane pobieranie, pusty folder oraz brak Protona."; color: theme.muted; font.pixelSize: 12 }
                                        }
                                    }
                                    RowLayout {
                                        Layout.fillWidth: true; spacing: 10
                                        Rectangle {
                                            Layout.fillWidth: true; height: 40; radius: 10
                                            color: theme.bg; border.color: theme.border; border.width: 1
                                            RowLayout {
                                                anchors.fill: parent; anchors.leftMargin: 12; anchors.rightMargin: 12; spacing: 8
                                                VecIcon { name: "folder"; size: 15; color: theme.muted }
                                                TextInput {
                                                    id: exeInp; Layout.fillWidth: true
                                                    color: theme.text; font.family: "monospace"; font.pixelSize: 12; clip: true
                                                    onAccepted: backend.checkMissingExe(text)
                                                    Text {
                                                        visible: !parent.text
                                                        text: "/home/user/.local/share/Steam/steamapps/common/Sniper Elite 4/Launcher/SniperElite4.exe"
                                                        color: theme.muted; font.family: "monospace"; font.pixelSize: 12
                                                        elide: Text.ElideMiddle; width: parent.width
                                                    }
                                                }
                                            }
                                        }
                                        ActionBtn { iconName: "search"; text: "Diagnozuj"; primary: true; height: 40; enabled: !backend.busy; onClicked: backend.checkMissingExe(exeInp.text) }
                                    }
                                }
                            }
                            Card {
                                visible: Boolean(exeResult && exeResult.findings && exeResult.findings.length > 0)
                                Layout.fillWidth: true; Layout.leftMargin: 26; Layout.rightMargin: 26; Layout.bottomMargin: 24
                                implicitHeight: erC.implicitHeight + 36
                                ColumnLayout {
                                    id: erC; anchors.fill: parent; anchors.margins: 18; spacing: 9
                                    Repeater {
                                        model: (exeResult && exeResult.findings) ? exeResult.findings : []
                                        delegate: RowLayout {
                                            Layout.fillWidth: true; spacing: 10
                                            Pill { label: modelData.severity; badgeColor: win.statusColor(modelData.severity); Layout.fillWidth: false; Layout.preferredWidth: implicitWidth }
                                            Text { text: modelData.message; color: theme.text; font.pixelSize: 12; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                        }
                                    }
                                    ActionBtn {
                                        visible: Boolean(exeResult && exeResult.matched_appid)
                                        iconName: "refresh"; text: "Zweryfikuj w Steam (AppID " + (exeResult.matched_appid || "") + ")"
                                        primary: true; Layout.topMargin: 6
                                        onClicked: backend.validateGame(exeResult.matched_appid)
                                    }
                                    Rectangle {
                                        visible: Boolean(exeResult && exeResult.exe_list && exeResult.exe_list.length > 0)
                                        Layout.fillWidth: true; implicitHeight: elTxt.implicitHeight + 14; radius: 8; color: theme.bg
                                        Text { id: elTxt; anchors.fill: parent; anchors.margins: 7; text: (exeResult && exeResult.exe_list) ? ("Znalezione .exe:\n" + exeResult.exe_list.join("\n")) : ""; color: theme.muted; font.family: "monospace"; font.pixelSize: 11; wrapMode: Text.WrapAnywhere }
                                    }
                                }
                            }
                        }

                        // Sub-tab 2: GPU / CPU / Wayland Compatibility Workarounds & Launch Option Combiner
                        ColumnLayout {
                            visible: win.diagSubTab === 2
                            Layout.fillWidth: true; spacing: 14

                            // Generator / Combiner Bar
                            Card {
                                Layout.fillWidth: true; Layout.leftMargin: 26; Layout.rightMargin: 26
                                implicitHeight: prGen.implicitHeight + 32
                                ColumnLayout {
                                    id: prGen; anchors.fill: parent; anchors.margins: 16; spacing: 10
                                    RowLayout {
                                        Layout.fillWidth: true; spacing: 12
                                        IconBadge { iconName: "cpu"; tint: theme.accent; boxSize: 34; iconSize: 17 }
                                        ColumnLayout {
                                            Layout.fillWidth: true; spacing: 1
                                            Text { text: "Obejścia kompatybilności GPU / CPU / Wayland (Steam Launch Options)"; color: theme.text; font.bold: true; font.pixelSize: 15; Layout.fillWidth: true }
                                            Text { text: "Zaznacz jedno lub kilka obejść, aby złożyć gotową linię do Steam → Właściwości gry → Opcje uruchamiania (nic nie jest modyfikowane automatycznie)."; color: theme.muted; font.pixelSize: 12; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                        }
                                    }
                                    RowLayout {
                                        Layout.fillWidth: true; spacing: 8
                                        Rectangle {
                                            Layout.fillWidth: true; height: 38; radius: 9; color: theme.bg; border.color: win.selectedProfileIDs.length > 0 ? theme.accent : theme.border; border.width: 1
                                            Text {
                                                anchors.fill: parent; anchors.leftMargin: 12; anchors.rightMargin: 12
                                                verticalAlignment: Text.AlignVCenter
                                                text: win.selectedProfileIDs.length > 0 ? win.combinedLaunchOption() : "%command%  (wybierz profile poniżej, aby połączyć)"
                                                color: win.selectedProfileIDs.length > 0 ? theme.accent : theme.muted
                                                font.family: "monospace"; font.pixelSize: 12; elide: Text.ElideMiddle
                                            }
                                        }
                                        ActionBtn { iconName: "trash"; text: "Wyczyść"; height: 38; enabled: win.selectedProfileIDs.length > 0; onClicked: win.selectedProfileIDs = [] }
                                        ActionBtn { iconName: "check"; text: "Kopiuj linię"; primary: true; height: 38; enabled: win.selectedProfileIDs.length > 0; onClicked: backend.copyText(win.combinedLaunchOption()) }
                                    }
                                    RowLayout {
                                        Layout.fillWidth: true; spacing: 6
                                        Repeater {
                                            model: [
                                                { id: "ALL", lbl: "Wszystkie" },
                                                { id: "REC", lbl: "Zalecane" },
                                                { id: "Starsze GPU", lbl: "Starsze GPU" },
                                                { id: "Nowsze GPU", lbl: "Nowsze GPU" },
                                                { id: "Multi-GPU", lbl: "Laptop / Multi-GPU" },
                                                { id: "CPU", lbl: "CPU" },
                                                { id: "Wayland/Obraz", lbl: "Wayland / FPS" },
                                                { id: "Diagnostyka", lbl: "Diagnostyka" }
                                            ]
                                            delegate: ActionBtn {
                                                text: modelData.lbl
                                                primary: win.profileFilter === modelData.id
                                                height: 30
                                                onClicked: win.profileFilter = modelData.id
                                            }
                                        }
                                        Item { Layout.fillWidth: true }
                                    }
                                }
                            }

                            // Profile Cards
                            ColumnLayout {
                                Layout.fillWidth: true; Layout.leftMargin: 26; Layout.rightMargin: 26; Layout.bottomMargin: 24; spacing: 10
                                Repeater {
                                    model: win.filteredProfiles()
                                    delegate: Card {
                                        id: profCard
                                        Layout.fillWidth: true; implicitHeight: pRow.implicitHeight + 28
                                        readonly property bool isPicked: win.selectedProfileIDs.indexOf(modelData.id) !== -1
                                        border.color: isPicked ? theme.accent : (modelData.recommended ? Qt.rgba(theme.ok.r, theme.ok.g, theme.ok.b, 0.45) : theme.border)
                                        RowLayout {
                                            id: pRow; anchors.fill: parent; anchors.margins: 14; spacing: 14
                                            ColumnLayout {
                                                Layout.fillWidth: true; spacing: 4
                                                RowLayout {
                                                    spacing: 7
                                                    Pill { visible: Boolean(modelData.recommended); label: "ZALECANE"; badgeColor: theme.ok }
                                                    Pill { label: modelData.category || "Profil"; badgeColor: theme.accent2 }
                                                }
                                                Text { text: modelData.title; color: theme.text; font.bold: true; font.pixelSize: 13; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                                Text { text: modelData.when_to_use; color: theme.muted; font.pixelSize: 12; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                                Text { visible: Boolean(modelData.reason); text: "Dopasowanie: " + (modelData.reason || ""); color: theme.ok; font.pixelSize: 11; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                                Rectangle {
                                                    visible: Boolean(modelData.launch_option || modelData.kernel_hint)
                                                    Layout.fillWidth: true; implicitHeight: pCmdTxt.implicitHeight + 12; radius: 7; color: theme.bg
                                                    Text {
                                                        id: pCmdTxt; anchors.fill: parent; anchors.margins: 6
                                                        text: modelData.launch_option ? modelData.launch_option : modelData.kernel_hint
                                                        color: modelData.launch_option ? theme.accent : theme.warn
                                                        font.family: "monospace"; font.pixelSize: 11; wrapMode: Text.WrapAnywhere
                                                    }
                                                }
                                                Text { visible: Boolean(modelData.caveat); text: "Uwaga: " + (modelData.caveat || ""); color: theme.muted; font.pixelSize: 11; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                            }
                                            ColumnLayout {
                                                spacing: 6
                                                Layout.preferredWidth: 108
                                                ActionBtn {
                                                    Layout.fillWidth: true; Layout.preferredWidth: 108
                                                    visible: Boolean(modelData.launch_option)
                                                    iconName: profCard.isPicked ? "check" : "sparkle"
                                                    text: profCard.isPicked ? "Wybrane" : "Dodaj"
                                                    primary: profCard.isPicked
                                                    height: 32
                                                    onClicked: win.toggleProfileID(modelData.id)
                                                }
                                                ActionBtn {
                                                    Layout.fillWidth: true; Layout.preferredWidth: 108
                                                    visible: Boolean(modelData.copyable && (modelData.launch_option || modelData.kernel_hint))
                                                    text: "Kopiuj"
                                                    height: 30
                                                    onClicked: backend.copyText(modelData.launch_option ? modelData.launch_option : modelData.kernel_hint)
                                                }
                                            }
                                        }
                                    }
                                }
                            }
                        }
                    }
                }

                // === 6: AKTUALIZACJE I OPCJE ===
                ScrollView {
                    clip: true; contentWidth: availableWidth
                    ColumnLayout {
                        width: parent.width; spacing: 16
                        Item { height: 8 }

                        Card {
                            Layout.fillWidth: true; Layout.leftMargin: 26; Layout.rightMargin: 26
                            implicitHeight: upCol.implicitHeight + 36
                            ColumnLayout {
                                id: upCol; anchors.fill: parent; anchors.margins: 18; spacing: 12
                                RowLayout {
                                    Layout.fillWidth: true; spacing: 12
                                    Image { source: backend.assetsBaseUrl + "/kscheck.svg"; sourceSize.width: 88; sourceSize.height: 88; width: 44; height: 44; smooth: true }
                                    ColumnLayout {
                                        Layout.fillWidth: true; spacing: 2
                                        Text { text: "Auto-Aktualizacja (GitHub Releases + SHA-256)"; color: theme.text; font.bold: true; font.pixelSize: 15; Layout.fillWidth: true }
                                        Text { text: "Zainstalowana: v" + backend.version + "  ·  Najnowsza: " + (updateInfo.latest_version ? ("v" + updateInfo.latest_version) : "nie sprawdzono"); color: theme.muted; font.pixelSize: 12; Layout.fillWidth: true }
                                    }
                                    ActionBtn { iconName: "refresh"; text: "Sprawdź teraz"; enabled: !backend.busy; onClicked: backend.checkUpdates() }
                                    ActionBtn {
                                        iconName: "download"; text: "Zainstaluj"; primary: true
                                        enabled: Boolean(!backend.busy && updateInfo && updateInfo.update_available)
                                        onClicked: openConfirm("Auto-Aktualizacja kscheck", "Weryfikacja SHA-256", "Pobiera nową binarkę Go oraz interfejs QML z GitHub Releases.", "", false, function() { backend.applyUpdate() })
                                    }
                                }
                                Text { visible: Boolean(updateInfo && updateInfo.error); text: updateInfo.error || ""; color: theme.warn; font.pixelSize: 12 }
                                Rectangle {
                                    visible: Boolean(updateInfo && updateInfo.release_notes)
                                    Layout.fillWidth: true; implicitHeight: rnTxt.implicitHeight + 16; radius: 9; color: theme.bg; border.color: theme.border; border.width: 1
                                    Text { id: rnTxt; anchors.fill: parent; anchors.margins: 8; text: win.plainNotes(updateInfo.release_notes); color: theme.muted; font.pixelSize: 11; wrapMode: Text.WordWrap }
                                }
                                Rectangle {
                                    Layout.fillWidth: true; height: 44; radius: 10; color: theme.cardAlt
                                    RowLayout {
                                        anchors.fill: parent; anchors.leftMargin: 14; anchors.rightMargin: 14
                                        Text { text: "Automatycznie sprawdzaj aktualizacje przy starcie"; color: theme.text; font.pixelSize: 13; Layout.fillWidth: true }
                                        ToggleSwitch { checked: configData.auto_check_updates !== false; onToggled: function(v) { backend.setConfigValue("auto_check_updates", v ? "true" : "false") } }
                                    }
                                }
                            }
                        }

                        Card {
                            Layout.fillWidth: true; Layout.leftMargin: 26; Layout.rightMargin: 26
                            implicitHeight: optCol.implicitHeight + 36
                            ColumnLayout {
                                id: optCol; anchors.fill: parent; anchors.margins: 18; spacing: 12
                                RowLayout {
                                    Layout.fillWidth: true; spacing: 12
                                    IconBadge { iconName: "settings"; tint: theme.accent; boxSize: 36; iconSize: 18 }
                                    ColumnLayout {
                                        Layout.fillWidth: true
                                        Text { text: "Motyw wyglądu i Auto-Konfiguracja"; color: theme.text; font.bold: true; font.pixelSize: 15; Layout.fillWidth: true }
                                        Text { text: backend.configPath; color: theme.muted; font.family: "monospace"; font.pixelSize: 11; elide: Text.ElideMiddle; Layout.fillWidth: true }
                                    }
                                    ActionBtn { iconName: "sparkle"; text: "Auto-wykryj i zapisz"; primary: true; enabled: !backend.busy; onClicked: backend.runAutoConfig() }
                                }
                                RowLayout {
                                    spacing: 8
                                    Repeater {
                                        model: ["aurora", "midnight", "breeze", "emerald", "amber", "light"]
                                        delegate: Rectangle {
                                            height: 40; width: 118; radius: 10
                                            readonly property var pal: win.palettes[modelData]
                                            readonly property bool isSel: win.activeTheme === modelData
                                            color: isSel ? Qt.rgba(pal.accent.r, pal.accent.g, pal.accent.b, 0.18) : theme.cardAlt
                                            border.width: isSel ? 2 : 1
                                            border.color: isSel ? pal.accent : theme.border
                                            RowLayout {
                                                anchors.centerIn: parent; spacing: 8
                                                Rectangle { width: 14; height: 14; radius: 7; color: pal.accent; border.width: 1; border.color: "#ffffff44" }
                                                Text { text: pal.label; color: theme.text; font.pixelSize: 12; font.bold: isSel }
                                            }
                                            MouseArea { anchors.fill: parent; cursorShape: Qt.PointingHandCursor; onClicked: { win.activeTheme = modelData; backend.setConfigValue("theme", modelData) } }
                                        }
                                    }
                                }
                                Rectangle {
                                    Layout.fillWidth: true; height: 44; radius: 10; color: theme.cardAlt
                                    RowLayout {
                                        anchors.fill: parent; anchors.leftMargin: 14; anchors.rightMargin: 14
                                        Text { text: "Powiadomienia pulpitu (notify-send / kdialog)"; color: theme.text; font.pixelSize: 13; Layout.fillWidth: true }
                                        ToggleSwitch { checked: Boolean(configData.notify_on_issues); onToggled: function(v) { backend.setConfigValue("notify_on_issues", v ? "true" : "false") } }
                                    }
                                }
                                Rectangle {
                                    Layout.fillWidth: true; height: 44; radius: 10; color: theme.cardAlt
                                    RowLayout {
                                        anchors.fill: parent; anchors.leftMargin: 14; anchors.rightMargin: 14
                                        Text { text: "Pokazuj jako INFO poprawne pliki steam_appid.txt"; color: theme.text; font.pixelSize: 13; Layout.fillWidth: true }
                                        ToggleSwitch { checked: Boolean(configData.show_benign_steam_appid); onToggled: function(v) { backend.setConfigValue("show_benign_steam_appid", v ? "true" : "false") } }
                                    }
                                }
                            }
                        }

                        Card {
                            Layout.fillWidth: true; Layout.leftMargin: 26; Layout.rightMargin: 26; Layout.bottomMargin: 24
                            implicitHeight: intCol.implicitHeight + 36
                            ColumnLayout {
                                id: intCol; anchors.fill: parent; anchors.margins: 18; spacing: 12
                                RowLayout { spacing: 10
                                    IconBadge { iconName: "shield"; tint: theme.accent2; boxSize: 32; iconSize: 16 }
                                    Text { text: "Integracja KDE Plasma / systemd"; color: theme.text; font.bold: true; font.pixelSize: 15 }
                                }
                                Rectangle {
                                    Layout.fillWidth: true; height: 50; radius: 10; color: theme.cardAlt
                                    RowLayout {
                                        anchors.fill: parent; anchors.leftMargin: 14; anchors.rightMargin: 12; spacing: 12
                                        Text { text: "Skrót w menu aplikacji KDE (kscheck.desktop)"; color: theme.text; font.pixelSize: 13; Layout.fillWidth: true }
                                        Pill { label: backend.desktopInstalled ? "DODANY" : "BRAK"; badgeColor: backend.desktopInstalled ? theme.ok : theme.muted }
                                        ActionBtn { text: backend.desktopInstalled ? "Usuń" : "Dodaj"; height: 32; onClicked: backend.toggleDesktopEntry() }
                                    }
                                }
                                Rectangle {
                                    Layout.fillWidth: true; height: 50; radius: 10; color: theme.cardAlt
                                    RowLayout {
                                        anchors.fill: parent; anchors.leftMargin: 14; anchors.rightMargin: 12; spacing: 12
                                        Text { text: "Harmonogram sprawdzania (systemd --user, co " + (configData.auto_check_hours || 6) + "h)"; color: theme.text; font.pixelSize: 13; Layout.fillWidth: true }
                                        Pill { label: backend.timerInstalled ? "AKTYWNY" : "WYŁĄCZONY"; badgeColor: backend.timerInstalled ? theme.ok : theme.muted }
                                        ActionBtn { text: backend.timerInstalled ? "Usuń" : "Włącz"; height: 32; enabled: !backend.busy; onClicked: backend.toggleTimer() }
                                    }
                                }
                            }
                        }
                    }
                }

                // === 7: LOGI I ENCYKLOPEDIA ===
                ColumnLayout {
                    spacing: 12
                    RowLayout {
                        Layout.leftMargin: 26; Layout.rightMargin: 26; Layout.topMargin: 18; spacing: 8
                        ActionBtn { iconName: "terminal"; text: "Logi i raporty"; primary: win.logSubTab === 0; onClicked: win.logSubTab = 0 }
                        ActionBtn { iconName: "book"; text: "Encyklopedia błędów"; primary: win.logSubTab === 1; onClicked: win.logSubTab = 1 }
                        Item { Layout.fillWidth: true }
                        ActionBtn { visible: win.logSubTab === 0; iconName: "download"; text: "Eksportuj raport"; onClicked: backend.exportReport() }
                        ActionBtn { visible: win.logSubTab === 0; iconName: "archive"; text: "Archiwizuj logi"; onClicked: backend.archiveLogs() }
                    }
                    RowLayout {
                        visible: win.logSubTab === 0
                        Layout.fillWidth: true; Layout.fillHeight: true; Layout.leftMargin: 26; Layout.rightMargin: 26; Layout.bottomMargin: 24; spacing: 14
                        Card {
                            Layout.preferredWidth: 300; Layout.fillHeight: true
                            ListView {
                                anchors.fill: parent; anchors.margins: 8; spacing: 4; clip: true
                                model: logsList
                                delegate: Rectangle {
                                    width: ListView.view.width; height: 48; radius: 8; color: lm.containsMouse ? theme.cardAlt : "transparent"
                                    RowLayout {
                                        anchors.fill: parent; anchors.margins: 8; spacing: 9
                                        VecIcon { name: "terminal"; size: 14; color: theme.accent }
                                        ColumnLayout {
                                            Layout.fillWidth: true; spacing: 1
                                            Text { text: modelData.label; color: theme.text; font.pixelSize: 12; elide: Text.ElideMiddle; Layout.fillWidth: true }
                                            Text { text: win.fmtBytes(modelData.size); color: theme.muted; font.pixelSize: 10 }
                                        }
                                    }
                                    MouseArea { id: lm; anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor; onClicked: backend.loadLogFile(modelData.path) }
                                }
                            }
                        }
                        Card {
                            Layout.fillWidth: true; Layout.fillHeight: true
                            ColumnLayout {
                                anchors.fill: parent; anchors.margins: 14; spacing: 8
                                Text { text: win.viewerTitle; color: theme.accent; font.bold: true; font.pixelSize: 13 }
                                Rectangle {
                                    Layout.fillWidth: true; Layout.fillHeight: true; radius: 8; color: theme.bg; border.color: theme.border; border.width: 1
                                    ScrollView {
                                        anchors.fill: parent; anchors.margins: 8; clip: true
                                        TextArea { readOnly: true; text: win.viewerBody; color: theme.text; font.family: "monospace"; font.pixelSize: 11; wrapMode: Text.WrapAnywhere; background: Rectangle { color: "transparent" } }
                                    }
                                }
                            }
                        }
                    }
                    ScrollView {
                        visible: win.logSubTab === 1
                        Layout.fillWidth: true; Layout.fillHeight: true; Layout.leftMargin: 26; Layout.rightMargin: 26; Layout.bottomMargin: 24
                        clip: true; contentWidth: availableWidth
                        ColumnLayout {
                            width: parent.width; spacing: 12
                            Repeater {
                                model: encyclopedia
                                delegate: Card {
                                    Layout.fillWidth: true; implicitHeight: ec.implicitHeight + 30
                                    ColumnLayout {
                                        id: ec; anchors.fill: parent; anchors.margins: 16; spacing: 5
                                        RowLayout {
                                            spacing: 10
                                            IconBadge { iconName: "book"; tint: theme.accent; boxSize: 28; iconSize: 14 }
                                            Text { text: modelData.title; color: theme.accent; font.bold: true; font.pixelSize: 14; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                        }
                                        Text { text: modelData.summary; color: theme.text; font.pixelSize: 12; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                        Repeater {
                                            model: modelData.body || []
                                            delegate: Text { text: "• " + modelData; color: theme.muted; font.pixelSize: 12; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                        }
                                    }
                                }
                            }
                        }
                    }
                }
            }

            // Bottom Progress Bar Strip
            Rectangle {
                Layout.fillWidth: true; height: 40; color: theme.sidebar
                Rectangle { anchors.top: parent.top; anchors.left: parent.left; anchors.right: parent.right; height: 1; color: theme.border }
                RowLayout {
                    anchors.fill: parent; anchors.leftMargin: 24; anchors.rightMargin: 24; spacing: 14
                    Rectangle { width: 8; height: 8; radius: 4; color: backend.busy ? theme.accent : theme.ok }
                    Text { text: backend.progressText; color: theme.muted; font.pixelSize: 12; Layout.fillWidth: true; elide: Text.ElideRight }
                    Rectangle {
                        width: 220; height: 7; radius: 4; color: theme.border
                        Rectangle {
                            width: parent.width * backend.progressValue; height: parent.height; radius: 4
                            gradient: Gradient {
                                orientation: Gradient.Horizontal
                                GradientStop { position: 0.0; color: backend.busy ? theme.accent : theme.ok }
                                GradientStop { position: 1.0; color: theme.accent2 }
                            }
                            Behavior on width { NumberAnimation { duration: 180 } }
                        }
                    }
                }
            }
        }
    }

    // ---- Confirmation / Polkit Root Preview Modal ----
    Rectangle {
        id: confirmOverlay
        visible: false
        anchors.fill: parent
        color: Qt.rgba(0, 0, 0, 0.65)
        z: 100
        MouseArea { anchors.fill: parent }
        Card {
            width: Math.min(580, parent.width - 60)
            implicitHeight: mc.implicitHeight + 44
            anchors.centerIn: parent
            border.color: win.modalNeedsRoot ? theme.warn : theme.borderHi
            ColumnLayout {
                id: mc; anchors.fill: parent; anchors.margins: 22; spacing: 12
                RowLayout {
                    spacing: 12
                    IconBadge { iconName: win.modalNeedsRoot ? "lock" : "shield"; tint: win.modalNeedsRoot ? theme.warn : theme.accent; boxSize: 38; iconSize: 19 }
                    ColumnLayout {
                        Layout.fillWidth: true; spacing: 2
                        Pill { visible: win.modalNeedsRoot; label: "ROOT / POLKIT"; badgeColor: theme.warn }
                        Text { text: win.modalTitle; color: theme.text; font.bold: true; font.pixelSize: 17; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                    }
                }
                Text { visible: Boolean(win.modalSubtitle); text: win.modalSubtitle; color: theme.accent; font.pixelSize: 12; font.bold: true }
                Text { text: win.modalBody; color: theme.muted; font.pixelSize: 13; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                Rectangle {
                    visible: Boolean(win.modalCmd)
                    Layout.fillWidth: true; implicitHeight: mcmd.implicitHeight + 18; radius: 9; color: theme.bg; border.color: theme.border; border.width: 1
                    Text { id: mcmd; anchors.fill: parent; anchors.margins: 9; text: win.modalCmd; color: theme.accent2; font.family: "monospace"; font.pixelSize: 11; wrapMode: Text.WrapAnywhere }
                }
                Text {
                    visible: win.modalNeedsRoot
                    text: "System otworzy natywne okno uwierzytelniania administratora (Polkit / pkexec). Aplikacja nie widzi ani nie zapisuje Twojego hasła."
                    color: theme.muted; font.pixelSize: 11; wrapMode: Text.WordWrap; Layout.fillWidth: true
                }
                RowLayout {
                    Layout.alignment: Qt.AlignRight; spacing: 10
                    ActionBtn { text: "Anuluj"; onClicked: confirmOverlay.visible = false }
                    ActionBtn {
                        iconName: win.modalNeedsRoot ? "lock" : "check"
                        text: win.modalNeedsRoot ? "Autoryzuj i wykonaj" : "Potwierdź"
                        primary: true
                        onClicked: { confirmOverlay.visible = false; if (win.modalCallback) win.modalCallback() }
                    }
                }
            }
        }
    }

    // ---- Toast ----
    Rectangle {
        visible: win.toastVisible
        z: 120
        anchors.right: parent.right; anchors.bottom: parent.bottom
        anchors.rightMargin: 24; anchors.bottomMargin: 54
        width: Math.min(460, toastRow.implicitWidth + 30); height: 42; radius: 11
        color: theme.card; border.width: 1; border.color: win.statusColor(win.toastLevel)
        RowLayout {
            id: toastRow
            anchors.centerIn: parent; spacing: 8
            VecIcon { name: win.toastLevel === "OK" ? "check" : "alert"; size: 15; color: win.statusColor(win.toastLevel) }
            Text { text: win.toastText; color: theme.text; font.pixelSize: 12; elide: Text.ElideRight; Layout.maximumWidth: 390 }
        }
    }
}

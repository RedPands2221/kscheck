import QtQuick
import QtQuick.Controls.Basic
import QtQuick.Layouts
import QtQuick.Window
import QtQuick.Shapes

ApplicationWindow {
    id: win
    visible: true
    width: 1320
    height: 840
    minimumWidth: 1020
    minimumHeight: 680
    title: "kscheck v3 — Steam, Proton & Linux Core"
    color: theme.bg

    // ---- Reactive State ----
    property int currentPage: 0
    property string activeTheme: "midnight"
    property var reportData: ({ games: [], libraries: [], issues: [], privileged_fixes: [], fixes: { empty_download_dirs: [], incomplete_compatdirs: [], orphan_compatdirs: [], validate_ids: [], manual_commands: [], broken_symlinks: [] }, env: { core: { gpus: [] }, proton_logs: [], vulkan_icds: [], dri_nodes: [], custom_proton_tools: [] }, cnt_ok: 0, cnt_warn: 0, cnt_fail: 0, health_score: 0, scan_duration_ms: 0 })
    property var testResults: []
    property var exeResult: ({})
    property var updateInfo: ({})
    property var configData: ({ theme: "midnight", notify_on_issues: true, auto_check_updates: true, show_benign_steam_appid: false, low_space_warn_gb: 10, auto_check_hours: 6 })
    property var encyclopedia: []
    property var logsList: []
    property var activityLog: []
    property var selectedGame: null
    property string gameSearch: ""
    property string gameFilter: "ALL"
    property string gameSort: "status"
    property int logSubTab: 0
    property string viewerTitle: "Podglad logu"
    property string viewerBody: "Wybierz plik raportu lub ~/steam-*.log z listy po lewej."
    property string kernelLogText: "Kliknij 'Zaladuj logi jadra', aby odczytac bledy z journalctl -k -b."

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
        "midnight": { label: "Midnight", bg: "#090d14", sidebar: "#0f1520", card: "#141c29", cardAlt: "#1a2434", border: "#253348", borderHi: "#354965", text: "#edf2f9", muted: "#889ab3", accent: "#38bdf8", accent2: "#2dd4bf", accentFg: "#06131c", ok: "#34d399", warn: "#fbbf24", fail: "#fb7185", info: "#60a5fa", glow: "#38bdf8" },
        "aurora":   { label: "CachyOS",  bg: "#081113", sidebar: "#0d1a1d", card: "#122327", cardAlt: "#182e33", border: "#224046", borderHi: "#2f5861", text: "#e6f6f4", muted: "#80aba6", accent: "#2dd4bf", accent2: "#38bdf8", accentFg: "#051916", ok: "#4ade80", warn: "#fbbf24", fail: "#fb7185", info: "#38bdf8", glow: "#2dd4bf" },
        "breeze":   { label: "KDE Dark", bg: "#14161a", sidebar: "#1b1e24", card: "#21252c", cardAlt: "#282d36", border: "#353c48", borderHi: "#485161", text: "#eff0f1", muted: "#9aa2ae", accent: "#3daee9", accent2: "#1d99f3", accentFg: "#07161e", ok: "#2ecc71", warn: "#fdbc4b", fail: "#da4453", info: "#3daee9", glow: "#3daee9" },
        "emerald":  { label: "Emerald",  bg: "#0a120f", sidebar: "#101b16", card: "#15241e", cardAlt: "#1c3028", border: "#274439", borderHi: "#355d4e", text: "#e6f5ed", muted: "#86ab98", accent: "#34d399", accent2: "#2dd4bf", accentFg: "#051810", ok: "#4ade80", warn: "#fbbf24", fail: "#fb7185", info: "#60a5fa", glow: "#34d399" },
        "amber":    { label: "Amber",    bg: "#120f0a", sidebar: "#1a150f", card: "#231c14", cardAlt: "#2d2419", border: "#403324", borderHi: "#56442f", text: "#f7efe4", muted: "#b49e84", accent: "#f59e0b", accent2: "#fb923c", accentFg: "#1a1002", ok: "#34d399", warn: "#fbbf24", fail: "#fb7185", info: "#60a5fa", glow: "#f59e0b" },
        "light":    { label: "Daylight", bg: "#f1f5f9", sidebar: "#e6ecf3", card: "#ffffff", cardAlt: "#f6f8fb", border: "#d0dae6", borderHi: "#b4c3d6", text: "#0f172a", muted: "#52637a", accent: "#0284c7", accent2: "#0d9488", accentFg: "#ffffff", ok: "#059669", warn: "#d97706", fail: "#e11d48", info: "#2563eb", glow: "#38bdf8" }
    })
    readonly property var theme: palettes[activeTheme] || palettes["midnight"]
    readonly property var envInfo: (reportData && reportData.env) ? reportData.env : ({ core: { gpus: [] }, vulkan_icds: [], dri_nodes: [], custom_proton_tools: [], proton_logs: [] })
    readonly property var coreInfo: (envInfo && envInfo.core) ? envInfo.core : ({ gpus: [] })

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

    // ---- Ambient Background Glow ----
    Rectangle {
        width: 520; height: 520; radius: 260
        x: 120; y: -240
        color: theme.glow
        opacity: 0.055
        z: 0
    }
    Rectangle {
        width: 420; height: 420; radius: 210
        x: win.width - 260; y: win.height - 260
        color: theme.accent2
        opacity: 0.045
        z: 0
    }

    // ---- Reusable Components ----
    component Card: Rectangle {
        color: theme.card
        border.color: theme.border
        border.width: 1
        radius: 14
    }

    component Pill: Rectangle {
        property string label: ""
        property color badgeColor: theme.ok
        height: 22
        radius: 11
        width: pTxt.implicitWidth + 16
        color: Qt.rgba(badgeColor.r, badgeColor.g, badgeColor.b, 0.16)
        border.color: Qt.rgba(badgeColor.r, badgeColor.g, badgeColor.b, 0.42)
        border.width: 1
        Text {
            id: pTxt
            anchors.centerIn: parent
            text: parent.label
            color: parent.badgeColor
            font.pixelSize: 10
            font.bold: true
            font.letterSpacing: 0.4
        }
    }

    component ActionBtn: Rectangle {
        id: ab
        property string text: ""
        property bool primary: false
        property bool danger: false
        signal clicked()
        height: 36
        implicitWidth: abTxt.implicitWidth + 28
        radius: 10
        opacity: enabled ? 1.0 : 0.45
        color: {
            if (primary) return abMa.pressed ? Qt.darker(theme.accent, 1.15) : (abMa.containsMouse ? Qt.lighter(theme.accent, 1.09) : theme.accent)
            if (danger) return abMa.containsMouse ? Qt.rgba(theme.fail.r, theme.fail.g, theme.fail.b, 0.25) : Qt.rgba(theme.fail.r, theme.fail.g, theme.fail.b, 0.12)
            return abMa.containsMouse ? theme.cardAlt : theme.card
        }
        border.width: primary ? 0 : 1
        border.color: danger ? theme.fail : (abMa.containsMouse ? theme.borderHi : theme.border)
        Behavior on color { ColorAnimation { duration: 110 } }
        Text {
            id: abTxt
            anchors.centerIn: parent
            text: ab.text
            font.pixelSize: 12
            font.bold: true
            color: ab.primary ? theme.accentFg : (ab.danger ? theme.fail : theme.text)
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

    // ---- Main Shell ----
    RowLayout {
        anchors.fill: parent
        spacing: 0
        z: 1

        // Sidebar Rail
        Rectangle {
            Layout.fillHeight: true
            Layout.preferredWidth: 244
            color: theme.sidebar
            Rectangle { anchors.right: parent.right; anchors.top: parent.top; anchors.bottom: parent.bottom; width: 1; color: theme.border }

            ColumnLayout {
                anchors.fill: parent
                anchors.margins: 16
                spacing: 6

                // Brand Header
                RowLayout {
                    Layout.fillWidth: true
                    spacing: 12
                    Layout.bottomMargin: 12
                    Rectangle {
                        width: 40; height: 40; radius: 12
                        gradient: Gradient {
                            orientation: Gradient.Horizontal
                            GradientStop { position: 0.0; color: theme.accent }
                            GradientStop { position: 1.0; color: theme.accent2 }
                        }
                        Text { anchors.centerIn: parent; text: "KS"; color: theme.accentFg; font.bold: true; font.pixelSize: 15 }
                    }
                    ColumnLayout {
                        spacing: 1
                        Text { text: "kscheck"; color: theme.text; font.bold: true; font.pixelSize: 18 }
                        Text { text: "v" + backend.version + " · Go Engine"; color: theme.accent; font.pixelSize: 11; font.bold: true }
                    }
                }

                // Navigation
                Repeater {
                    model: [
                        { idx: 0, glyph: "◉", label: "Przeglad" },
                        { idx: 1, glyph: "▦", label: "Gry i manifesty" },
                        { idx: 2, glyph: "✦", label: "Auto-Naprawa" },
                        { idx: 3, glyph: "⚙", label: "Linux Core" },
                        { idx: 4, glyph: "◈", label: "Testy na zywo" },
                        { idx: 5, glyph: "⌕", label: "Brak .exe" },
                        { idx: 6, glyph: "↻", label: "Aktualizacje i Opcje" },
                        { idx: 7, glyph: "▤", label: "Logi i pomoc" }
                    ]
                    delegate: Rectangle {
                        Layout.fillWidth: true
                        height: 39
                        radius: 10
                        readonly property bool active: win.currentPage === modelData.idx
                        color: active ? Qt.rgba(theme.accent.r, theme.accent.g, theme.accent.b, 0.15) : (nMa.containsMouse ? theme.card : "transparent")
                        border.width: active ? 1 : 0
                        border.color: Qt.rgba(theme.accent.r, theme.accent.g, theme.accent.b, 0.42)
                        Behavior on color { ColorAnimation { duration: 100 } }
                        RowLayout {
                            anchors.fill: parent
                            anchors.leftMargin: 14
                            anchors.rightMargin: 10
                            spacing: 11
                            Text {
                                text: modelData.glyph
                                color: active ? theme.accent : theme.muted
                                font.pixelSize: 14
                                Layout.preferredWidth: 18
                                horizontalAlignment: Text.AlignHCenter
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

                // Quick System Card
                Card {
                    Layout.fillWidth: true
                    implicitHeight: sideEnv.implicitHeight + 22
                    ColumnLayout {
                        id: sideEnv
                        anchors.fill: parent
                        anchors.margins: 11
                        spacing: 5
                        Text {
                            text: (reportData.env && reportData.env.distro_name) ? reportData.env.distro_name : "Linux"
                            color: theme.text; font.bold: true; font.pixelSize: 12
                            elide: Text.ElideRight; Layout.fillWidth: true
                        }
                        Text {
                            text: ((reportData.env && reportData.env.desktop) ? reportData.env.desktop : "?") + " · " + ((reportData.env && reportData.env.session_type) ? reportData.env.session_type : "?")
                            color: theme.muted; font.pixelSize: 11
                        }
                        RowLayout {
                            spacing: 6
                            Rectangle { width: 8; height: 8; radius: 4; color: reportData.steam_running ? theme.warn : theme.ok }
                            Text { text: reportData.steam_running ? "Steam otwarty" : "Steam zamkniety"; color: theme.muted; font.pixelSize: 11 }
                        }
                        RowLayout {
                            spacing: 6
                            Rectangle { width: 8; height: 8; radius: 4; color: (reportData.env && reportData.env.core && reportData.env.core.polkit_agent) ? theme.ok : theme.warn }
                            Text {
                                text: (reportData.env && reportData.env.core && reportData.env.core.polkit_agent) ? ("Polkit OK") : "Polkit / sudo"
                                color: theme.muted; font.pixelSize: 11
                            }
                        }
                    }
                }

                // DRY-RUN Switch
                Rectangle {
                    Layout.fillWidth: true
                    height: 36; radius: 10
                    color: backend.dryRun ? Qt.rgba(theme.warn.r, theme.warn.g, theme.warn.b, 0.16) : theme.card
                    border.width: 1; border.color: backend.dryRun ? theme.warn : theme.border
                    RowLayout {
                        anchors.fill: parent; anchors.leftMargin: 12; anchors.rightMargin: 12
                        Text {
                            text: backend.dryRun ? "DRY-RUN: AKTYWNY" : "DRY-RUN: WYLACZONY"
                            color: backend.dryRun ? theme.warn : theme.muted
                            font.pixelSize: 11; font.bold: true; Layout.fillWidth: true
                        }
                        Rectangle { width: 9; height: 9; radius: 5; color: backend.dryRun ? theme.warn : theme.borderHi }
                    }
                    MouseArea { anchors.fill: parent; cursorShape: Qt.PointingHandCursor; onClicked: backend.setDryRun(!backend.dryRun) }
                }
            }
        }

        // Main Workspace
        ColumnLayout {
            Layout.fillWidth: true
            Layout.fillHeight: true
            spacing: 0

            // Top Bar
            Rectangle {
                Layout.fillWidth: true
                height: 66
                color: "transparent"
                Rectangle { anchors.bottom: parent.bottom; anchors.left: parent.left; anchors.right: parent.right; height: 1; color: theme.border }
                RowLayout {
                    anchors.fill: parent
                    anchors.leftMargin: 26; anchors.rightMargin: 26
                    spacing: 12
                    ColumnLayout {
                        Layout.fillWidth: true
                        spacing: 1
                        Text {
                            text: [
                                "Centrum diagnostyki",
                                "Gry i manifesty",
                                "Auto-Naprawa i Root / Polkit",
                                "Linux Core i Kernel",
                                "Aktywne testy rownolegle",
                                "Diagnostyka Missing game executable",
                                "Aktualizacje i Auto-Konfiguracja",
                                "Logi i encyklopedia"
                            ][win.currentPage]
                            color: theme.text; font.bold: true; font.pixelSize: 19
                        }
                        Text {
                            text: "Silnik Go · " + (reportData.scan_duration_ms || 0) + " ms · " + ((reportData.env && reportData.env.kernel) ? ("kernel " + reportData.env.kernel) : "")
                            color: theme.muted; font.pixelSize: 11
                        }
                    }

                    Pill {
                        visible: Boolean(reportData.scan_duration_ms)
                        label: "⚡ " + (reportData.scan_duration_ms || 0) + " ms"
                        badgeColor: theme.accent2
                    }
                    ActionBtn { text: "Skanuj"; enabled: !backend.busy; onClicked: backend.scan() }
                    ActionBtn {
                        text: "Testuj GPU"
                        enabled: !backend.busy
                        onClicked: { win.currentPage = 4; backend.runAllTests() }
                    }
                    ActionBtn {
                        text: "Napraw wszystko"
                        primary: true
                        enabled: !backend.busy
                        onClicked: {
                            var fx = reportData.fixes || { empty_download_dirs: [], incomplete_compatdirs: [], validate_ids: [] }
                            openConfirm(
                                "Auto-Naprawa uzytkownika",
                                "Bezpieczne, odwracalne akcje bez hasla",
                                "• Puste downloading/: " + (fx.empty_download_dirs || []).length +
                                "\n• Niepelne compatdata/ (.bak): " + (fx.incomplete_compatdirs || []).length +
                                "\n• Weryfikacje Steam: " + (fx.validate_ids || []).length +
                                "\n\n" + (backend.dryRun ? "TRYB DRY-RUN: zadne zmiany nie zostana zapisane." : "AppID 480 (Spacewar) oraz zapisy gier sa bezpiecznie pomijane."),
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
                Layout.leftMargin: 24; Layout.rightMargin: 24; Layout.topMargin: 14
                height: 48
                radius: 11
                color: Qt.rgba(theme.accent.r, theme.accent.g, theme.accent.b, 0.14)
                border.width: 1; border.color: theme.accent
                RowLayout {
                    anchors.fill: parent; anchors.leftMargin: 16; anchors.rightMargin: 10
                    spacing: 12
                    Text {
                        text: "Dostepna nowa wersja kscheck v" + (updateInfo.latest_version || "") + " (obecna: v" + backend.version + ") — weryfikacja SHA-256"
                        color: theme.text; font.bold: true; font.pixelSize: 12; Layout.fillWidth: true
                    }
                    ActionBtn {
                        text: "Aktualizuj teraz"
                        primary: true; height: 32
                        enabled: !backend.busy
                        onClicked: openConfirm("Auto-Aktualizacja kscheck", "Weryfikacja SHA-256 z GitHub Releases", "Pobiera i atomowo podmienia binarke Go oraz interfejs QML (poprzednia wersja zapisywana jako .prev).", "", false, function() { backend.applyUpdate() })
                    }
                }
            }

            // Page Stack
            StackLayout {
                Layout.fillWidth: true
                Layout.fillHeight: true
                currentIndex: win.currentPage

                // === 0: OVERVIEW ===
                ScrollView {
                    clip: true; contentWidth: availableWidth
                    ColumnLayout {
                        width: parent.width; spacing: 18
                        Item { height: 10 }

                        // Hero Card
                        Card {
                            Layout.fillWidth: true
                            Layout.leftMargin: 24; Layout.rightMargin: 24
                            implicitHeight: heroRow.implicitHeight + 36
                            RowLayout {
                                id: heroRow
                                anchors.fill: parent; anchors.margins: 18
                                spacing: 26

                                Item {
                                    width: 126; height: 126
                                    Shape {
                                        anchors.fill: parent
                                        preferredRendererType: Shape.CurveRenderer
                                        ShapePath {
                                            fillColor: "transparent"
                                            strokeColor: theme.border
                                            strokeWidth: 11
                                            capStyle: ShapePath.RoundCap
                                            PathAngleArc { centerX: 63; centerY: 63; radiusX: 52; radiusY: 52; startAngle: -90; sweepAngle: 360 }
                                        }
                                        ShapePath {
                                            fillColor: "transparent"
                                            strokeColor: win.scoreColor(reportData.health_score || 0)
                                            strokeWidth: 11
                                            capStyle: ShapePath.RoundCap
                                            PathAngleArc { centerX: 63; centerY: 63; radiusX: 52; radiusY: 52; startAngle: -90; sweepAngle: Math.max(3, (reportData.health_score || 0) * 3.6) }
                                        }
                                    }
                                    Column {
                                        anchors.centerIn: parent
                                        Text { anchors.horizontalCenter: parent.horizontalCenter; text: String(reportData.health_score || 0); color: theme.text; font.bold: true; font.pixelSize: 32 }
                                        Text { anchors.horizontalCenter: parent.horizontalCenter; text: "HEALTH"; color: theme.muted; font.pixelSize: 10; font.bold: true; font.letterSpacing: 1.2 }
                                    }
                                }

                                ColumnLayout {
                                    Layout.fillWidth: true; spacing: 8
                                    RowLayout {
                                        spacing: 10
                                        Pill { label: (reportData.cnt_fail > 0) ? "WYMAGA NAPRAWY" : ((reportData.cnt_warn > 0) ? "UWAGA" : "ZDROWY"); badgeColor: win.scoreColor(reportData.health_score || 0) }
                                        Pill { label: "Go · " + (reportData.scan_duration_ms || 0) + " ms"; badgeColor: theme.accent }
                                    }
                                    Text {
                                        text: (reportData.cnt_fail > 0) ? "Wykryto problemy wymagajace interwencji" : ((reportData.cnt_warn > 0) ? "System dziala dobrze — kilka pozycji do sprawdzenia" : "Steam, Proton i Linux Core sa w swietnej kondycji")
                                        color: theme.text; font.bold: true; font.pixelSize: 18; wrapMode: Text.WordWrap; Layout.fillWidth: true
                                    }
                                    Text {
                                        text: "OK: " + (reportData.cnt_ok || 0) + "  ·  Uwagi: " + (reportData.cnt_warn || 0) + "  ·  Bledy: " + (reportData.cnt_fail || 0) + "  ·  Protony: " + ((reportData.compat_tools || []).length + ((reportData.env && reportData.env.custom_proton_tools) ? reportData.env.custom_proton_tools.length : 0))
                                        color: theme.muted; font.pixelSize: 13
                                    }
                                    RowLayout {
                                        spacing: 8; Layout.topMargin: 4
                                        ActionBtn { text: "Linux Core"; height: 32; onClicked: win.currentPage = 3 }
                                        ActionBtn { text: "Diagnozuj .exe"; height: 32; onClicked: win.currentPage = 5 }
                                        ActionBtn { text: "Sprawdz aktualizacje"; height: 32; enabled: !backend.busy; onClicked: backend.checkUpdates() }
                                    }
                                }
                            }
                        }

                        // KPI Row
                        RowLayout {
                            Layout.fillWidth: true
                            Layout.leftMargin: 24; Layout.rightMargin: 24
                            spacing: 14
                            Repeater {
                                model: {
                                    var fx = reportData.fixes || { empty_download_dirs: [], incomplete_compatdirs: [], validate_ids: [], orphan_compatdirs: [] }
                                    var autoCnt = (fx.empty_download_dirs || []).length + (fx.incomplete_compatdirs || []).length + (fx.validate_ids || []).length
                                    var privNeeded = (reportData.privileged_fixes || []).filter(function(f) { return f.needed }).length
                                    var c = (reportData.env && reportData.env.core) ? reportData.env.core : {}
                                    return [
                                        { lbl: "Gry i manifesty", val: String((reportData.games || []).length), sub: (reportData.libraries || []).length + " bibliotek", col: theme.accent },
                                        { lbl: "Auto-naprawy", val: String(autoCnt), sub: "Bez hasla (.bak)", col: autoCnt > 0 ? theme.warn : theme.ok },
                                        { lbl: "Linux Core (root)", val: String(privNeeded), sub: (reportData.privileged_fixes || []).length + " opcji tuningu", col: privNeeded > 0 ? theme.fail : theme.ok },
                                        { lbl: "RAM / ZRAM", val: Math.round(c.mem_used_pct || 0) + "%", sub: c.zram_active ? "ZRAM aktywny" : "Swap klasyczny", col: theme.accent2 }
                                    ]
                                }
                                delegate: Card {
                                    Layout.fillWidth: true; height: 92
                                    Rectangle { anchors.top: parent.top; anchors.left: parent.left; anchors.right: parent.right; height: 3; radius: 2; color: modelData.col; opacity: 0.7 }
                                    ColumnLayout {
                                        anchors.fill: parent; anchors.margins: 14; spacing: 2
                                        Text { text: modelData.lbl; color: theme.muted; font.pixelSize: 12 }
                                        Text { text: modelData.val; color: modelData.col; font.bold: true; font.pixelSize: 26 }
                                        Text { text: modelData.sub; color: theme.muted; font.pixelSize: 11 }
                                    }
                                }
                            }
                        }

                        // Issues Card
                        Card {
                            Layout.fillWidth: true
                            Layout.leftMargin: 24; Layout.rightMargin: 24
                            Layout.bottomMargin: 24
                            implicitHeight: ovIss.implicitHeight + 32
                            ColumnLayout {
                                id: ovIss
                                anchors.fill: parent; anchors.margins: 16; spacing: 10
                                RowLayout {
                                    Layout.fillWidth: true
                                    Text { text: "Najwazniejsze problemy"; color: theme.text; font.bold: true; font.pixelSize: 15; Layout.fillWidth: true }
                                    ActionBtn { text: "Otworz Auto-Naprawe"; height: 30; onClicked: win.currentPage = 2 }
                                }
                                Repeater {
                                    model: ((reportData.issues || []).filter(function(i) { return i.severity === "BLAD" || i.severity === "UWAGA" })).slice(0, 14)
                                    delegate: Rectangle {
                                        Layout.fillWidth: true
                                        implicitHeight: ir.implicitHeight + 16
                                        radius: 9; color: theme.cardAlt
                                        RowLayout {
                                            id: ir
                                            anchors.fill: parent; anchors.margins: 8; anchors.leftMargin: 12; spacing: 10
                                            Pill { label: modelData.severity; badgeColor: win.statusColor(modelData.severity) }
                                            ColumnLayout {
                                                Layout.fillWidth: true; spacing: 2
                                                Text { text: modelData.message; color: theme.text; font.pixelSize: 12; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                                Text { visible: Boolean(modelData.remediation); text: modelData.remediation || ""; color: theme.muted; font.pixelSize: 11; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                            }
                                            ActionBtn {
                                                visible: Boolean(modelData.appid && modelData.appid !== "480")
                                                text: "Zweryfikuj"; height: 28
                                                onClicked: backend.validateGame(modelData.appid)
                                            }
                                        }
                                    }
                                }
                                Text {
                                    visible: ((reportData.issues || []).filter(function(i) { return i.severity === "BLAD" || i.severity === "UWAGA" })).length === 0
                                    text: "Zero wykrytych bledow i ostrzezen."
                                    color: theme.ok; font.pixelSize: 13
                                }
                            }
                        }
                    }
                }

                // === 1: GAMES ===
                RowLayout {
                    spacing: 0
                    ColumnLayout {
                        Layout.fillWidth: true; Layout.fillHeight: true; Layout.margins: 22; spacing: 12
                        RowLayout {
                            Layout.fillWidth: true; spacing: 8
                            TextField {
                                Layout.fillWidth: true
                                placeholderText: "Szukaj gry lub AppID..."
                                color: theme.text; placeholderTextColor: theme.muted
                                background: Rectangle { color: theme.card; border.color: theme.border; border.width: 1; radius: 10 }
                                leftPadding: 14; rightPadding: 14; implicitHeight: 38
                                onTextChanged: win.gameSearch = text
                            }
                            Repeater {
                                model: [{ id: "ALL", l: "Wszystkie" }, { id: "BLAD", l: "Bledy" }, { id: "UWAGA", l: "Uwagi" }, { id: "OK", l: "OK" }, { id: "TOOLS", l: "Protony" }]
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
                                    width: ListView.view.width; height: 56; radius: 9
                                    readonly property bool isSel: Boolean(win.selectedGame && win.selectedGame.appid === modelData.appid)
                                    color: isSel ? Qt.rgba(theme.accent.r, theme.accent.g, theme.accent.b, 0.16) : (gMa.containsMouse ? theme.cardAlt : "transparent")
                                    border.width: isSel ? 1 : 0; border.color: theme.accent
                                    RowLayout {
                                        anchors.fill: parent; anchors.leftMargin: 12; anchors.rightMargin: 14; spacing: 12
                                        Pill { label: modelData.status; badgeColor: win.statusColor(modelData.status) }
                                        ColumnLayout {
                                            Layout.fillWidth: true; spacing: 2
                                            Text { text: modelData.name; color: theme.text; font.bold: true; font.pixelSize: 13; elide: Text.ElideRight; Layout.fillWidth: true }
                                            Text { text: "AppID " + modelData.appid + " · " + (modelData.state_desc || "?"); color: theme.muted; font.pixelSize: 11; elide: Text.ElideRight; Layout.fillWidth: true }
                                        }
                                        ColumnLayout {
                                            spacing: 3; Layout.preferredWidth: 100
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

                    // Slide-Over Inspector
                    Rectangle {
                        visible: Boolean(win.selectedGame)
                        Layout.fillHeight: true; Layout.preferredWidth: 350
                        color: theme.sidebar
                        Rectangle { anchors.left: parent.left; anchors.top: parent.top; anchors.bottom: parent.bottom; width: 1; color: theme.border }
                        ScrollView {
                            anchors.fill: parent; contentWidth: availableWidth
                            ColumnLayout {
                                width: parent.width; spacing: 10
                                Item { height: 12 }
                                RowLayout {
                                    Layout.fillWidth: true; Layout.leftMargin: 18; Layout.rightMargin: 18
                                    Text { text: win.selectedGame ? win.selectedGame.name : ""; color: theme.text; font.bold: true; font.pixelSize: 16; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                    ActionBtn { text: "✕"; height: 30; implicitWidth: 34; onClicked: win.selectedGame = null }
                                }
                                ColumnLayout {
                                    Layout.fillWidth: true; Layout.leftMargin: 18; Layout.rightMargin: 18; spacing: 7
                                    Pill { visible: Boolean(win.selectedGame); label: win.selectedGame ? win.selectedGame.status : ""; badgeColor: win.selectedGame ? win.statusColor(win.selectedGame.status) : theme.ok }
                                    Text { text: win.selectedGame ? ("AppID: " + win.selectedGame.appid + "  ·  " + win.fmtBytes(win.selectedGame.size_on_disk)) : ""; color: theme.muted; font.pixelSize: 12; font.family: "monospace" }
                                    Text { text: win.selectedGame ? ("StateFlags: " + win.selectedGame.state_desc) : ""; color: theme.text; font.pixelSize: 12; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                    Text { text: win.selectedGame ? ("Katalog:\n" + (win.selectedGame.game_path || "-")) : ""; color: theme.muted; font.pixelSize: 11; font.family: "monospace"; wrapMode: Text.WrapAnywhere; Layout.fillWidth: true }
                                    Text { text: win.selectedGame ? ("compatdata:\n" + (win.selectedGame.compat_path || "(brak)")) : ""; color: theme.muted; font.pixelSize: 11; font.family: "monospace"; wrapMode: Text.WrapAnywhere; Layout.fillWidth: true }
                                    Text {
                                        visible: Boolean(win.selectedGame && win.selectedGame.issues && win.selectedGame.issues.length > 0)
                                        text: (win.selectedGame && win.selectedGame.issues) ? ("Uwagi:\n" + win.selectedGame.issues.join("\n")) : ""
                                        color: theme.warn; font.pixelSize: 11; wrapMode: Text.WordWrap; Layout.fillWidth: true
                                    }
                                    Item { height: 6 }
                                    ActionBtn { Layout.fillWidth: true; text: "Zweryfikuj w Steam"; primary: true; enabled: Boolean(!backend.busy && win.selectedGame && win.selectedGame.appid !== "480"); onClicked: backend.validateGame(win.selectedGame.appid) }
                                    ActionBtn {
                                        Layout.fillWidth: true; text: "Reset prefiksu (.bak)"; danger: true
                                        enabled: Boolean(!backend.busy && win.selectedGame && win.selectedGame.appid !== "480" && win.selectedGame.compat_path)
                                        onClicked: {
                                            var gid = win.selectedGame.appid
                                            openConfirm("Reset prefiksu Proton", "AppID " + gid, "Przeniesie compatdata/" + gid + " do kopii .bak_<data>. Wymaga zamknietego Steam.", "", false, function() { backend.resetPrefix(gid) })
                                        }
                                    }
                                    ActionBtn { Layout.fillWidth: true; text: "Otworz folder gry"; enabled: Boolean(win.selectedGame && win.selectedGame.game_path); onClicked: backend.openFolder(win.selectedGame.game_path) }
                                }
                                Item { height: 14 }
                            }
                        }
                    }
                }

                // === 2: AUTO-FIX & POLKIT ===
                ScrollView {
                    clip: true; contentWidth: availableWidth
                    ColumnLayout {
                        width: parent.width; spacing: 16
                        Item { height: 8 }

                        Card {
                            Layout.fillWidth: true; Layout.leftMargin: 24; Layout.rightMargin: 24
                            implicitHeight: ufCol.implicitHeight + 32
                            ColumnLayout {
                                id: ufCol
                                anchors.fill: parent; anchors.margins: 18; spacing: 9
                                Text { text: "A. Bezpieczne naprawy uzytkownika (bez hasla, odwracalne)"; color: theme.text; font.bold: true; font.pixelSize: 15 }
                                CheckBox { text: "Puste steamapps/downloading/ (" + ((reportData.fixes && reportData.fixes.empty_download_dirs) ? reportData.fixes.empty_download_dirs.length : 0) + ")"; checked: win.fixDl; onToggled: win.fixDl = checked; contentItem: Text { text: parent.text; color: theme.text; leftPadding: 28; verticalAlignment: Text.AlignVCenter; font.pixelSize: 13 } }
                                CheckBox { text: "Niepelne compatdata/ -> kopia .bak (" + ((reportData.fixes && reportData.fixes.incomplete_compatdirs) ? reportData.fixes.incomplete_compatdirs.length : 0) + ")"; checked: win.fixCompat; onToggled: win.fixCompat = checked; contentItem: Text { text: parent.text; color: theme.text; leftPadding: 28; verticalAlignment: Text.AlignVCenter; font.pixelSize: 13 } }
                                CheckBox { text: "Kolejka steam://validate/ (" + ((reportData.fixes && reportData.fixes.validate_ids) ? reportData.fixes.validate_ids.length : 0) + ")"; checked: win.fixValidate; onToggled: win.fixValidate = checked; contentItem: Text { text: parent.text; color: theme.text; leftPadding: 28; verticalAlignment: Text.AlignVCenter; font.pixelSize: 13 } }
                                CheckBox { text: "Odswiez cache Steam (htmlcache / httpcache / appinfo.vdf)"; checked: win.fixCache; onToggled: win.fixCache = checked; contentItem: Text { text: parent.text; color: theme.text; leftPadding: 28; verticalAlignment: Text.AlignVCenter; font.pixelSize: 13 } }
                                CheckBox { text: "Archiwizuj logi ~/steam-*.log (" + ((reportData.env && reportData.env.proton_logs) ? reportData.env.proton_logs.length : 0) + ")"; checked: win.fixLogs; onToggled: win.fixLogs = checked; contentItem: Text { text: parent.text; color: theme.text; leftPadding: 28; verticalAlignment: Text.AlignVCenter; font.pixelSize: 13 } }
                                RowLayout {
                                    spacing: 10; Layout.topMargin: 6
                                    ActionBtn { text: backend.dryRun ? "Symuluj naprawy" : "Wykonaj wybrane"; primary: true; enabled: !backend.busy; onClicked: backend.runFixAll(win.fixDl, win.fixCompat, win.fixValidate, win.fixCache, win.fixLogs) }
                                    ActionBtn { text: backend.dryRun ? "Wylacz DRY-RUN" : "Wlacz DRY-RUN"; onClicked: backend.setDryRun(!backend.dryRun) }
                                }
                            }
                        }

                        Card {
                            Layout.fillWidth: true; Layout.leftMargin: 24; Layout.rightMargin: 24
                            implicitHeight: pfCol.implicitHeight + 32
                            ColumnLayout {
                                id: pfCol
                                anchors.fill: parent; anchors.margins: 18; spacing: 10
                                RowLayout {
                                    Layout.fillWidth: true
                                    ColumnLayout {
                                        Layout.fillWidth: true; spacing: 2
                                        Text { text: "B. Linux Core / Naprawy systemowe (natywne haslo root Polkit)"; color: theme.text; font.bold: true; font.pixelSize: 15 }
                                        Text { text: "Aplikacja nigdy nie dziala jako root. Klikniecie otwiera bezpieczne okno Polkit (pkexec) dla pojedynczej komendy."; color: theme.muted; font.pixelSize: 12 }
                                    }
                                    ActionBtn {
                                        text: "Wykonaj zalecane"
                                        enabled: Boolean(!backend.busy && (reportData.privileged_fixes || []).some(function(f) { return f.needed }))
                                        onClicked: openConfirm("Autoryzacja Polkit (Root)", "Wszystkie zalecane naprawy systemowe", "System wyswietli bezpieczne okno hasla administratora dla kazdej zalecanej operacji.", "", true, function() { backend.runAllNeededPrivFixes() })
                                    }
                                }
                                Repeater {
                                    model: reportData.privileged_fixes || []
                                    delegate: Rectangle {
                                        Layout.fillWidth: true; implicitHeight: pfr.implicitHeight + 20; radius: 10; color: theme.cardAlt
                                        border.width: modelData.needed ? 1 : 0; border.color: Qt.rgba(theme.warn.r, theme.warn.g, theme.warn.b, 0.5)
                                        RowLayout {
                                            id: pfr
                                            anchors.fill: parent; anchors.margins: 10; anchors.leftMargin: 14; spacing: 12
                                            ColumnLayout {
                                                Layout.fillWidth: true; spacing: 3
                                                RowLayout {
                                                    spacing: 8
                                                    Pill { label: modelData.needed ? "ZALECANE" : "OPCJONALNE"; badgeColor: modelData.needed ? theme.warn : theme.info }
                                                    Pill { label: modelData.category || "SYSTEM"; badgeColor: win.catColor(modelData.category) }
                                                    Pill { visible: Boolean(modelData.current && modelData.target); label: (modelData.current || "") + " → " + (modelData.target || ""); badgeColor: theme.accent2 }
                                                }
                                                Text { text: modelData.title; color: theme.text; font.bold: true; font.pixelSize: 13 }
                                                Text { text: modelData.reason; color: theme.muted; font.pixelSize: 11; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                                Text { text: modelData.preview; color: theme.accent; font.family: "monospace"; font.pixelSize: 11; wrapMode: Text.WrapAnywhere; Layout.fillWidth: true }
                                            }
                                            ActionBtn {
                                                text: "Autoryzuj i ustaw"
                                                enabled: !backend.busy
                                                onClicked: openConfirm(modelData.title, "Wymaga uprawnien root (Polkit / pkexec)", modelData.reason, modelData.preview, true, function() { backend.runPrivilegedFixById(modelData.id) })
                                            }
                                        }
                                    }
                                }
                            }
                        }

                        Card {
                            Layout.fillWidth: true; Layout.leftMargin: 24; Layout.rightMargin: 24; Layout.bottomMargin: 24
                            height: 210
                            ColumnLayout {
                                anchors.fill: parent; anchors.margins: 14; spacing: 8
                                RowLayout {
                                    Layout.fillWidth: true
                                    Text { text: "Dziennik operacji na zywo"; color: theme.text; font.bold: true; font.pixelSize: 13; Layout.fillWidth: true }
                                    ActionBtn { text: "Wyczysc"; height: 28; onClicked: win.activityLog = [] }
                                }
                                ListView {
                                    Layout.fillWidth: true; Layout.fillHeight: true; clip: true
                                    model: win.activityLog
                                    onCountChanged: positionViewAtEnd()
                                    ScrollBar.vertical: ScrollBar { policy: ScrollBar.AsNeeded }
                                    delegate: Text {
                                        width: ListView.view.width
                                        text: "[" + modelData.ts + "] [" + modelData.sev + "] " + modelData.msg
                                        color: win.statusColor(modelData.sev); font.family: "monospace"; font.pixelSize: 11; wrapMode: Text.WrapAnywhere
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
                            Layout.fillWidth: true; Layout.leftMargin: 24; Layout.rightMargin: 24
                            columns: 2; rowSpacing: 14; columnSpacing: 14

                            Card {
                                Layout.fillWidth: true; implicitHeight: cpuCol.implicitHeight + 28
                                ColumnLayout {
                                    id: cpuCol; anchors.fill: parent; anchors.margins: 16; spacing: 6
                                    Pill { label: "CPU & SCHEDULER"; badgeColor: theme.accent }
                                    Text { text: win.coreInfo.cpu_model || "Procesor"; color: theme.text; font.bold: true; font.pixelSize: 14; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                    Text { text: "Watki: " + (win.coreInfo.cpu_threads || "?") + "  ·  Governor: " + (win.coreInfo.cpu_governor || "?") + "  ·  Uptime: " + (win.coreInfo.uptime_human || "?"); color: theme.muted; font.pixelSize: 12 }
                                    Text { text: "sched_ext: " + (win.coreInfo.sched_ext_state || "nieaktywny") + (win.coreInfo.sched_ext_ops ? (" (" + win.coreInfo.sched_ext_ops + ")") : ""); color: theme.accent2; font.pixelSize: 12; font.family: "monospace" }
                                }
                            }

                            Card {
                                Layout.fillWidth: true; implicitHeight: ramCol.implicitHeight + 28
                                ColumnLayout {
                                    id: ramCol; anchors.fill: parent; anchors.margins: 16; spacing: 6
                                    Pill { label: "RAM / SWAP / ZRAM"; badgeColor: theme.accent2 }
                                    Text { text: win.fmtBytes((win.coreInfo.mem_total_bytes || 0) - (win.coreInfo.mem_avail_bytes || 0)) + " / " + win.fmtBytes(win.coreInfo.mem_total_bytes || 0) + " (" + Math.round(win.coreInfo.mem_used_pct || 0) + "%)"; color: theme.text; font.bold: true; font.pixelSize: 14 }
                                    Rectangle {
                                        Layout.fillWidth: true; height: 7; radius: 4; color: theme.border
                                        Rectangle { width: parent.width * Math.min(1, (win.coreInfo.mem_used_pct || 0) / 100); height: parent.height; radius: 4; color: theme.accent2 }
                                    }
                                    Text { text: "Swap: " + win.fmtBytes(win.coreInfo.swap_total_bytes || 0) + "  ·  ZRAM: " + (win.coreInfo.zram_active ? "TAK" : "NIE") + "  ·  swappiness: " + (win.coreInfo.swappiness !== undefined && win.coreInfo.swappiness !== null ? win.coreInfo.swappiness : "?"); color: theme.muted; font.pixelSize: 12 }
                                }
                            }

                            Card {
                                Layout.fillWidth: true; implicitHeight: gpuCol.implicitHeight + 28
                                ColumnLayout {
                                    id: gpuCol; anchors.fill: parent; anchors.margins: 16; spacing: 6
                                    Pill { label: "GPU, WAYLAND & POLKIT"; badgeColor: theme.ok }
                                    Repeater {
                                        model: win.coreInfo.gpus || []
                                        delegate: Text { text: modelData.card + ": " + modelData.vendor + " (sterownik: " + (modelData.driver || "?") + ")"; color: theme.text; font.bold: true; font.pixelSize: 12 }
                                    }
                                    Text { text: "Vulkan ICD: " + ((win.envInfo.vulkan_icds || []).length) + "  ·  /dev/dri rw: " + (win.envInfo.dri_rw_ok ? "OK" : "BRAK") + "  ·  XWayland: " + (win.envInfo.xwayland_present ? "OK" : "BRAK"); color: theme.muted; font.pixelSize: 12 }
                                    Text { text: "Audio: " + (win.envInfo.audio_server || "brak") + "  ·  Polkit: " + (win.coreInfo.polkit_agent || "brak agenta"); color: theme.accent; font.pixelSize: 12; font.family: "monospace" }
                                }
                            }

                            Card {
                                Layout.fillWidth: true; implicitHeight: sysCol.implicitHeight + 28
                                ColumnLayout {
                                    id: sysCol; anchors.fill: parent; anchors.margins: 16; spacing: 5
                                    Pill { label: "PARAMETRY JADRA"; badgeColor: theme.warn }
                                    Text { text: "vm.max_map_count = " + (win.coreInfo.max_map_count !== null && win.coreInfo.max_map_count !== undefined ? win.coreInfo.max_map_count : "?"); color: theme.text; font.family: "monospace"; font.pixelSize: 12 }
                                    Text { text: "split_lock_mitigate = " + (win.coreInfo.split_lock_mitigate !== null && win.coreInfo.split_lock_mitigate !== undefined ? win.coreInfo.split_lock_mitigate : "?"); color: theme.text; font.family: "monospace"; font.pixelSize: 12 }
                                    Text { text: "inotify.max_user_watches = " + (win.coreInfo.inotify_max_watches !== null && win.coreInfo.inotify_max_watches !== undefined ? win.coreInfo.inotify_max_watches : "?"); color: theme.text; font.family: "monospace"; font.pixelSize: 12 }
                                    Text { text: "nofile hard = " + (win.coreInfo.nofile_unlimited ? "unlimited" : (win.coreInfo.nofile_hard || "?")) + "  ·  fstrim.timer = " + (win.coreInfo.fstrim_timer_active || "?"); color: theme.text; font.family: "monospace"; font.pixelSize: 12 }
                                }
                            }
                        }

                        // Orphan compatdata card
                        Card {
                            visible: Boolean(reportData.fixes && reportData.fixes.orphan_compatdirs && reportData.fixes.orphan_compatdirs.length > 0)
                            Layout.fillWidth: true; Layout.leftMargin: 24; Layout.rightMargin: 24
                            implicitHeight: orpCol.implicitHeight + 28
                            ColumnLayout {
                                id: orpCol; anchors.fill: parent; anchors.margins: 16; spacing: 8
                                RowLayout {
                                    Layout.fillWidth: true
                                    Text { text: "Osierocone prefiksy compatdata/ (" + ((reportData.fixes && reportData.fixes.orphan_compatdirs) ? reportData.fixes.orphan_compatdirs.length : 0) + ")"; color: theme.text; font.bold: true; font.pixelSize: 14; Layout.fillWidth: true }
                                    ActionBtn {
                                        text: "Archiwizuj (.bak)"
                                        enabled: !backend.busy
                                        onClicked: openConfirm("Archiwizuj osierocone prefiksy", "Kopia zapasowa .bak_<data>", "Przeniesie prefiksy po odinstalowanych grach do kopii .bak_<data> (przy zamknietym Steam). AppID 480 jest pomijany.", "", false, function() { backend.archiveOrphans() })
                                    }
                                }
                                Repeater {
                                    model: ((reportData.fixes && reportData.fixes.orphan_compatdirs) ? reportData.fixes.orphan_compatdirs : []).slice(0, 8)
                                    delegate: Text { text: "• AppID " + modelData.appid + "  (" + win.fmtBytes(modelData.size_bytes) + ")  —  " + modelData.path; color: theme.muted; font.family: "monospace"; font.pixelSize: 11; elide: Text.ElideMiddle; Layout.fillWidth: true }
                                }
                            }
                        }

                        // Kernel Error Log Viewer
                        Card {
                            Layout.fillWidth: true; Layout.leftMargin: 24; Layout.rightMargin: 24; Layout.bottomMargin: 24
                            implicitHeight: klCol.implicitHeight + 28
                            ColumnLayout {
                                id: klCol; anchors.fill: parent; anchors.margins: 16; spacing: 10
                                RowLayout {
                                    Layout.fillWidth: true
                                    Text { text: "Bledy jadra i GPU (journalctl -k -b)"; color: theme.text; font.bold: true; font.pixelSize: 14; Layout.fillWidth: true }
                                    ActionBtn { text: "Zaladuj logi jadra"; enabled: !backend.busy; onClicked: backend.loadKernelLogs() }
                                }
                                Rectangle {
                                    Layout.fillWidth: true; height: 180; radius: 8; color: theme.bg; border.color: theme.border; border.width: 1
                                    ScrollView {
                                        anchors.fill: parent; anchors.margins: 8; clip: true
                                        TextArea { readOnly: true; text: win.kernelLogText; color: theme.text; font.family: "monospace"; font.pixelSize: 11; wrapMode: Text.WrapAnywhere; background: Rectangle { color: "transparent" } }
                                    }
                                }
                            }
                        }
                    }
                }

                // === 4: LIVE TESTS ===
                ScrollView {
                    clip: true; contentWidth: availableWidth
                    ColumnLayout {
                        width: parent.width; spacing: 16
                        Item { height: 8 }
                        RowLayout {
                            Layout.fillWidth: true; Layout.leftMargin: 24; Layout.rightMargin: 24
                            Text { text: "Rownolegle testy Go: Vulkan, OpenGL, zapis bibliotek, GPU, Wayland/Audio/Polkit, limity, TLS i siec Steam."; color: theme.muted; font.pixelSize: 13; Layout.fillWidth: true }
                            ActionBtn { text: "Uruchom testy"; primary: true; enabled: !backend.busy; onClicked: backend.runAllTests() }
                        }
                        GridLayout {
                            Layout.fillWidth: true; Layout.leftMargin: 24; Layout.rightMargin: 24; Layout.bottomMargin: 24
                            columns: 2; rowSpacing: 14; columnSpacing: 14
                            Repeater {
                                model: testResults
                                delegate: Card {
                                    Layout.fillWidth: true; implicitHeight: tCol.implicitHeight + 28
                                    ColumnLayout {
                                        id: tCol; anchors.fill: parent; anchors.margins: 15; spacing: 6
                                        RowLayout {
                                            Layout.fillWidth: true; spacing: 8
                                            Text { text: modelData.name; color: theme.text; font.bold: true; font.pixelSize: 14; Layout.fillWidth: true }
                                            Pill { label: (modelData.duration_ms || 0) + " ms"; badgeColor: theme.accent2 }
                                            Pill { label: modelData.status; badgeColor: win.statusColor(modelData.status) }
                                        }
                                        Text { text: modelData.summary; color: theme.accent; font.bold: true; font.pixelSize: 12; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                        Text { text: modelData.details; color: theme.muted; font.family: "monospace"; font.pixelSize: 11; wrapMode: Text.WrapAnywhere; Layout.fillWidth: true }
                                    }
                                }
                            }
                        }
                    }
                }

                // === 5: MISSING EXE ===
                ScrollView {
                    clip: true; contentWidth: availableWidth
                    ColumnLayout {
                        width: parent.width; spacing: 16
                        Item { height: 8 }
                        Card {
                            Layout.fillWidth: true; Layout.leftMargin: 24; Layout.rightMargin: 24
                            implicitHeight: exC.implicitHeight + 32
                            ColumnLayout {
                                id: exC; anchors.fill: parent; anchors.margins: 18; spacing: 10
                                Text { text: "Wklej pelna sciezke z bledu 'Missing game executable'"; color: theme.text; font.bold: true; font.pixelSize: 15 }
                                RowLayout {
                                    Layout.fillWidth: true; spacing: 10
                                    TextField {
                                        id: exeInp; Layout.fillWidth: true
                                        placeholderText: "/home/user/.local/share/Steam/steamapps/common/Sniper Elite 4/Launcher/SniperElite4.exe"
                                        color: theme.text; placeholderTextColor: theme.muted; font.family: "monospace"
                                        background: Rectangle { color: theme.cardAlt; border.color: theme.border; border.width: 1; radius: 10 }
                                        leftPadding: 14; rightPadding: 14; implicitHeight: 40
                                        onAccepted: backend.checkMissingExe(text)
                                    }
                                    ActionBtn { text: "Diagnozuj"; primary: true; height: 40; enabled: !backend.busy; onClicked: backend.checkMissingExe(exeInp.text) }
                                }
                            }
                        }
                        Card {
                            visible: Boolean(exeResult && exeResult.findings && exeResult.findings.length > 0)
                            Layout.fillWidth: true; Layout.leftMargin: 24; Layout.rightMargin: 24; Layout.bottomMargin: 24
                            implicitHeight: erC.implicitHeight + 32
                            ColumnLayout {
                                id: erC; anchors.fill: parent; anchors.margins: 18; spacing: 8
                                Repeater {
                                    model: (exeResult && exeResult.findings) ? exeResult.findings : []
                                    delegate: RowLayout {
                                        Layout.fillWidth: true; spacing: 10
                                        Pill { label: modelData.severity; badgeColor: win.statusColor(modelData.severity) }
                                        Text { text: modelData.message; color: theme.text; font.pixelSize: 12; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                    }
                                }
                                ActionBtn {
                                    visible: Boolean(exeResult && exeResult.matched_appid)
                                    text: "Zweryfikuj w Steam (AppID " + (exeResult.matched_appid || "") + ")"
                                    primary: true; Layout.topMargin: 8
                                    onClicked: backend.validateGame(exeResult.matched_appid)
                                }
                                Text {
                                    visible: Boolean(exeResult && exeResult.exe_list && exeResult.exe_list.length > 0)
                                    text: (exeResult && exeResult.exe_list) ? ("Znalezione .exe:\n" + exeResult.exe_list.join("\n")) : ""
                                    color: theme.muted; font.family: "monospace"; font.pixelSize: 11; wrapMode: Text.WrapAnywhere; Layout.fillWidth: true
                                }
                            }
                        }
                    }
                }

                // === 6: UPDATES & CONFIG ===
                ScrollView {
                    clip: true; contentWidth: availableWidth
                    ColumnLayout {
                        width: parent.width; spacing: 16
                        Item { height: 8 }

                        // Auto-Update Card
                        Card {
                            Layout.fillWidth: true; Layout.leftMargin: 24; Layout.rightMargin: 24
                            implicitHeight: upCol.implicitHeight + 32
                            ColumnLayout {
                                id: upCol; anchors.fill: parent; anchors.margins: 18; spacing: 10
                                RowLayout {
                                    Layout.fillWidth: true; spacing: 10
                                    ColumnLayout {
                                        Layout.fillWidth: true; spacing: 2
                                        Text { text: "Auto-Aktualizacja (GitHub Releases + SHA-256)"; color: theme.text; font.bold: true; font.pixelSize: 15 }
                                        Text { text: "Obecna: v" + backend.version + "  ·  Najnowsza: " + (updateInfo.latest_version ? ("v" + updateInfo.latest_version) : "nie sprawdzono"); color: theme.muted; font.pixelSize: 12 }
                                    }
                                    ActionBtn { text: "Sprawdz teraz"; enabled: !backend.busy; onClicked: backend.checkUpdates() }
                                    ActionBtn {
                                        text: "Zainstaluj aktualizacje"
                                        primary: true
                                        enabled: Boolean(!backend.busy && updateInfo && updateInfo.update_available)
                                        onClicked: openConfirm("Auto-Aktualizacja kscheck", "Weryfikacja SHA-256", "Pobiera nowa binarke Go i interfejs QML z GitHub Releases.", "", false, function() { backend.applyUpdate() })
                                    }
                                }
                                Text {
                                    visible: Boolean(updateInfo && updateInfo.error)
                                    text: updateInfo.error || ""
                                    color: theme.warn; font.pixelSize: 12
                                }
                                Text {
                                    visible: Boolean(updateInfo && updateInfo.release_notes)
                                    text: updateInfo.release_notes || ""
                                    color: theme.muted; font.pixelSize: 11; wrapMode: Text.WordWrap; Layout.fillWidth: true
                                }
                                CheckBox {
                                    text: "Automatycznie sprawdzaj aktualizacje przy uruchomieniu"
                                    checked: configData.auto_check_updates !== false
                                    onToggled: backend.setConfigValue("auto_check_updates", checked ? "true" : "false")
                                    contentItem: Text { text: parent.text; color: theme.text; leftPadding: 28; verticalAlignment: Text.AlignVCenter; font.pixelSize: 13 }
                                }
                            }
                        }

                        // Themes & Config
                        Card {
                            Layout.fillWidth: true; Layout.leftMargin: 24; Layout.rightMargin: 24
                            implicitHeight: optCol.implicitHeight + 32
                            ColumnLayout {
                                id: optCol; anchors.fill: parent; anchors.margins: 18; spacing: 12
                                RowLayout {
                                    Layout.fillWidth: true
                                    ColumnLayout {
                                        Layout.fillWidth: true
                                        Text { text: "Wyglad i Auto-Konfiguracja"; color: theme.text; font.bold: true; font.pixelSize: 15 }
                                        Text { text: backend.configPath; color: theme.muted; font.family: "monospace"; font.pixelSize: 11 }
                                    }
                                    ActionBtn { text: "Auto-wykryj i zapisz"; primary: true; enabled: !backend.busy; onClicked: backend.runAutoConfig() }
                                }
                                RowLayout {
                                    spacing: 8
                                    Repeater {
                                        model: ["midnight", "aurora", "breeze", "emerald", "amber", "light"]
                                        delegate: Rectangle {
                                            height: 36; width: 108; radius: 10
                                            readonly property var pal: win.palettes[modelData]
                                            readonly property bool isSel: win.activeTheme === modelData
                                            color: isSel ? Qt.rgba(pal.accent.r, pal.accent.g, pal.accent.b, 0.2) : theme.cardAlt
                                            border.width: isSel ? 2 : 1
                                            border.color: isSel ? pal.accent : theme.border
                                            RowLayout {
                                                anchors.centerIn: parent; spacing: 7
                                                Rectangle { width: 12; height: 12; radius: 6; color: pal.accent }
                                                Text { text: pal.label; color: theme.text; font.pixelSize: 12; font.bold: isSel }
                                            }
                                            MouseArea { anchors.fill: parent; cursorShape: Qt.PointingHandCursor; onClicked: { win.activeTheme = modelData; backend.setConfigValue("theme", modelData) } }
                                        }
                                    }
                                }
                                CheckBox {
                                    text: "Powiadomienia pulpitu (notify-send / kdialog)"
                                    checked: Boolean(configData.notify_on_issues)
                                    onToggled: backend.setConfigValue("notify_on_issues", checked ? "true" : "false")
                                    contentItem: Text { text: parent.text; color: theme.text; leftPadding: 28; verticalAlignment: Text.AlignVCenter; font.pixelSize: 13 }
                                }
                                CheckBox {
                                    text: "Pokazuj jako INFO poprawne pliki steam_appid.txt"
                                    checked: Boolean(configData.show_benign_steam_appid)
                                    onToggled: backend.setConfigValue("show_benign_steam_appid", checked ? "true" : "false")
                                    contentItem: Text { text: parent.text; color: theme.text; leftPadding: 28; verticalAlignment: Text.AlignVCenter; font.pixelSize: 13 }
                                }
                            }
                        }

                        // KDE / systemd
                        Card {
                            Layout.fillWidth: true; Layout.leftMargin: 24; Layout.rightMargin: 24; Layout.bottomMargin: 24
                            implicitHeight: intCol.implicitHeight + 32
                            ColumnLayout {
                                id: intCol; anchors.fill: parent; anchors.margins: 18; spacing: 12
                                Text { text: "Integracja KDE Plasma / systemd"; color: theme.text; font.bold: true; font.pixelSize: 15 }
                                RowLayout {
                                    Layout.fillWidth: true; spacing: 12
                                    Text { text: "Skrot w menu aplikacji KDE (kscheck.desktop):"; color: theme.text; font.pixelSize: 13; Layout.fillWidth: true }
                                    Pill { label: backend.desktopInstalled ? "DODANY" : "BRAK"; badgeColor: backend.desktopInstalled ? theme.ok : theme.muted }
                                    ActionBtn { text: backend.desktopInstalled ? "Usun" : "Dodaj"; onClicked: backend.toggleDesktopEntry() }
                                }
                                RowLayout {
                                    Layout.fillWidth: true; spacing: 12
                                    Text { text: "Harmonogram sprawdzania (systemd --user, co " + (configData.auto_check_hours || 6) + "h):"; color: theme.text; font.pixelSize: 13; Layout.fillWidth: true }
                                    Pill { label: backend.timerInstalled ? "AKTYWNY" : "WYLACZONY"; badgeColor: backend.timerInstalled ? theme.ok : theme.muted }
                                    ActionBtn { text: backend.timerInstalled ? "Usun" : "Wlacz"; enabled: !backend.busy; onClicked: backend.toggleTimer() }
                                }
                            }
                        }
                    }
                }

                // === 7: LOGS & ENCYCLOPEDIA ===
                ColumnLayout {
                    spacing: 12
                    RowLayout {
                        Layout.leftMargin: 24; Layout.rightMargin: 24; Layout.topMargin: 18; spacing: 8
                        ActionBtn { text: "Logi i raporty"; primary: win.logSubTab === 0; onClicked: win.logSubTab = 0 }
                        ActionBtn { text: "Encyklopedia bledow"; primary: win.logSubTab === 1; onClicked: win.logSubTab = 1 }
                        Item { Layout.fillWidth: true }
                        ActionBtn { visible: win.logSubTab === 0; text: "Eksportuj raport"; onClicked: backend.exportReport() }
                        ActionBtn { visible: win.logSubTab === 0; text: "Archiwizuj ~/steam-*.log"; onClicked: backend.archiveLogs() }
                    }
                    RowLayout {
                        visible: win.logSubTab === 0
                        Layout.fillWidth: true; Layout.fillHeight: true; Layout.leftMargin: 24; Layout.rightMargin: 24; Layout.bottomMargin: 24; spacing: 14
                        Card {
                            Layout.preferredWidth: 290; Layout.fillHeight: true
                            ListView {
                                anchors.fill: parent; anchors.margins: 8; spacing: 4; clip: true
                                model: logsList
                                delegate: Rectangle {
                                    width: ListView.view.width; height: 46; radius: 8; color: lm.containsMouse ? theme.cardAlt : "transparent"
                                    ColumnLayout {
                                        anchors.fill: parent; anchors.margins: 7; spacing: 1
                                        Text { text: modelData.label; color: theme.text; font.pixelSize: 12; elide: Text.ElideMiddle; Layout.fillWidth: true }
                                        Text { text: win.fmtBytes(modelData.size); color: theme.muted; font.pixelSize: 10 }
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
                                ScrollView {
                                    Layout.fillWidth: true; Layout.fillHeight: true; clip: true
                                    TextArea { readOnly: true; text: win.viewerBody; color: theme.text; font.family: "monospace"; font.pixelSize: 11; wrapMode: Text.WrapAnywhere; background: Rectangle { color: "transparent" } }
                                }
                            }
                        }
                    }
                    ScrollView {
                        visible: win.logSubTab === 1
                        Layout.fillWidth: true; Layout.fillHeight: true; Layout.leftMargin: 24; Layout.rightMargin: 24; Layout.bottomMargin: 24
                        clip: true; contentWidth: availableWidth
                        ColumnLayout {
                            width: parent.width; spacing: 12
                            Repeater {
                                model: encyclopedia
                                delegate: Card {
                                    Layout.fillWidth: true; implicitHeight: ec.implicitHeight + 28
                                    ColumnLayout {
                                        id: ec; anchors.fill: parent; anchors.margins: 15; spacing: 5
                                        Text { text: modelData.title; color: theme.accent; font.bold: true; font.pixelSize: 14; wrapMode: Text.WordWrap; Layout.fillWidth: true }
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

            // Bottom Progress Bar
            Rectangle {
                Layout.fillWidth: true; height: 38; color: theme.sidebar
                Rectangle { anchors.top: parent.top; anchors.left: parent.left; anchors.right: parent.right; height: 1; color: theme.border }
                RowLayout {
                    anchors.fill: parent; anchors.leftMargin: 22; anchors.rightMargin: 22; spacing: 14
                    Text { text: backend.progressText; color: theme.muted; font.pixelSize: 12; Layout.fillWidth: true; elide: Text.ElideRight }
                    Rectangle {
                        width: 210; height: 7; radius: 4; color: theme.border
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

    // ---- Sleek Confirmation / Polkit Root Preview Modal ----
    Rectangle {
        id: confirmOverlay
        visible: false
        anchors.fill: parent
        color: Qt.rgba(0, 0, 0, 0.65)
        z: 100
        MouseArea { anchors.fill: parent }
        Card {
            width: Math.min(560, parent.width - 60)
            implicitHeight: mc.implicitHeight + 44
            anchors.centerIn: parent
            border.color: win.modalNeedsRoot ? theme.warn : theme.borderHi
            ColumnLayout {
                id: mc; anchors.fill: parent; anchors.margins: 22; spacing: 12
                RowLayout {
                    spacing: 10
                    Pill {
                        visible: win.modalNeedsRoot
                        label: "ROOT / POLKIT"
                        badgeColor: theme.warn
                    }
                    Text { text: win.modalTitle; color: theme.text; font.bold: true; font.pixelSize: 17; wrapMode: Text.WordWrap; Layout.fillWidth: true }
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
                    text: "Po kliknieciu system otworzy natywne okno uwierzytelniania administratora (Polkit / pkexec). Aplikacja nie zapisuje ani nie widzi Twojego hasla."
                    color: theme.muted; font.pixelSize: 11; wrapMode: Text.WordWrap; Layout.fillWidth: true
                }
                RowLayout {
                    Layout.alignment: Qt.AlignRight; spacing: 10
                    ActionBtn { text: "Anuluj"; onClicked: confirmOverlay.visible = false }
                    ActionBtn {
                        text: win.modalNeedsRoot ? "Autoryzuj i wykonaj" : "Potwierdz"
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
        anchors.rightMargin: 24; anchors.bottomMargin: 52
        width: Math.min(460, tt.implicitWidth + 36); height: 42; radius: 11
        color: theme.card; border.width: 1; border.color: win.statusColor(win.toastLevel)
        Text { id: tt; anchors.centerIn: parent; text: win.toastText; color: theme.text; font.pixelSize: 12; elide: Text.ElideRight; width: Math.min(420, implicitWidth) }
    }
}

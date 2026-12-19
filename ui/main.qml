import QtQuick
import QtQuick.Controls.Basic
import QtQuick.Layouts
import QtQuick.Window
import QtQuick.Shapes

ApplicationWindow {
    id: win
    visible: true
    width: 1240
    height: 800
    minimumWidth: 980
    minimumHeight: 650
    title: "kscheck — Steam & Proton Repair"
    color: theme.bg

    // ---- Reactive State ----
    property int currentPage: 0
    property var reportData: ({ games: [], libraries: [], issues: [], fixes: { empty_download_dirs: [], incomplete_compatdirs: [], validate_ids: [], manual_commands: [], broken_symlinks: [] }, env: {}, cnt_ok: 0, cnt_warn: 0, cnt_fail: 0, health_score: 0 })
    property var privFixes: []
    property var testResults: []
    property var exeResult: ({})
    property var configData: ({ theme: "slate", notify_on_issues: true, show_benign_steam_appid: false, low_space_warn_gb: 10, auto_check_hours: 6 })
    property var encyclopedia: []
    property var logsList: []
    property var activityLog: []
    property var selectedGame: null
    property string gameSearch: ""
    property string gameFilter: "ALL"
    property string gameSort: "status"
    property int logSubTab: 0
    property string viewerTitle: "Podglad logu"
    property string viewerBody: "Wybierz raport lub plik ~/steam-*.log z listy po lewej."
    property string activeTheme: "slate"

    property bool fixDl: true
    property bool fixCompat: true
    property bool fixValidate: true
    property bool fixCache: false
    property bool fixLogs: false

    // Pending confirmation modal
    property string modalTitle: ""
    property string modalBody: ""
    property string modalCmd: ""
    property var modalCallback: null

    // Toast
    property string toastText: ""
    property string toastLevel: "OK"
    property bool toastVisible: false

    // ---- Themes ----
    readonly property var palettes: ({
        "slate":   { bg: "#10151c", sidebar: "#151c26", card: "#1a2330", cardAlt: "#202b3b", border: "#2a384c", text: "#e6edf5", muted: "#8ea0b5", accent: "#3daee9", accentFg: "#08131a", ok: "#34d399", warn: "#fbbf24", fail: "#f87171", info: "#60a5fa", isLight: false },
        "cachy":   { bg: "#0d1618", sidebar: "#121f22", card: "#17272b", cardAlt: "#1e3237", border: "#28434a", text: "#e4f4f2", muted: "#86aba8", accent: "#2dd4bf", accentFg: "#061b18", ok: "#4ade80", warn: "#fbbf24", fail: "#fb7185", info: "#38bdf8", isLight: false },
        "emerald": { bg: "#0e1713", sidebar: "#13201a", card: "#182921", cardAlt: "#20362c", border: "#2b493b", text: "#e5f4ec", muted: "#89ac9a", accent: "#34d399", accentFg: "#061910", ok: "#4ade80", warn: "#fbbf24", fail: "#f87171", info: "#60a5fa", isLight: false },
        "amber":   { bg: "#16130f", sidebar: "#1e1913", card: "#262018", cardAlt: "#31291f", border: "#443829", text: "#f5ede2", muted: "#b29f88", accent: "#f59e0b", accentFg: "#1a1102", ok: "#34d399", warn: "#fbbf24", fail: "#f87171", info: "#60a5fa", isLight: false },
        "light":   { bg: "#f3f6fa", sidebar: "#e9eef5", card: "#ffffff", cardAlt: "#f6f8fb", border: "#d2dbe6", text: "#16202e", muted: "#5a6b80", accent: "#2563eb", accentFg: "#ffffff", ok: "#059669", warn: "#d97706", fail: "#dc2626", info: "#0284c7", isLight: true }
    })
    readonly property var theme: palettes[activeTheme] || palettes["slate"]

    function statusColor(sev) {
        if (sev === "BLAD") return theme.fail
        if (sev === "UWAGA") return theme.warn
        if (sev === "OK") return theme.ok
        return theme.info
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

    function scoreColor(s) {
        if (s >= 80) return theme.ok
        if (s >= 50) return theme.warn
        return theme.fail
    }

    function openConfirm(title, body, cmd, cb) {
        modalTitle = title
        modalBody = body
        modalCmd = cmd || ""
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

    function refreshAllFromBackend() {
        try { reportData = JSON.parse(backend.reportJson || "{}") } catch (e) {}
        try { privFixes = JSON.parse(backend.privFixesJson || "[]") } catch (e) {}
        try { configData = JSON.parse(backend.configJson || "{}") } catch (e) {}
        try { encyclopedia = JSON.parse(backend.encyclopediaJson || "[]") } catch (e) {}
        try { logsList = JSON.parse(backend.logsListJson || "[]") } catch (e) {}
        if (configData && configData.theme && palettes[configData.theme]) {
            activeTheme = configData.theme
        }
    }

    Connections {
        target: backend
        function onStateChanged() { refreshAllFromBackend() }
        function onTestsUpdated() {
            try { testResults = JSON.parse(backend.testsJson || "[]") } catch (e) {}
        }
        function onExeResultChanged() {
            try { exeResult = JSON.parse(backend.exeResultJson || "{}") } catch (e) {}
        }
        function onLogAdded(sev, msg) {
            var copy = activityLog.slice()
            copy.push({ sev: sev, msg: msg, ts: Qt.formatTime(new Date(), "hh:mm:ss") })
            if (copy.length > 200) copy = copy.slice(copy.length - 200)
            activityLog = copy
        }
        function onToastRequested(sev, msg) {
            toastLevel = sev
            toastText = msg
            toastVisible = true
            toastTimer.restart()
        }
        function onLogContentReady(title, body) {
            viewerTitle = title
            viewerBody = body
        }
    }

    Timer {
        id: toastTimer
        interval: 4200
        onTriggered: toastVisible = false
    }

    Component.onCompleted: {
        refreshAllFromBackend()
        backend.scan()
    }

    // ---- Reusable Controls ----
    component Card: Rectangle {
        color: theme.card
        border.color: theme.border
        border.width: 1
        radius: 12
    }

    component Pill: Rectangle {
        property string label: ""
        property color badgeColor: theme.ok
        height: 24
        radius: 12
        width: pillLbl.implicitWidth + 18
        color: Qt.rgba(badgeColor.r, badgeColor.g, badgeColor.b, 0.16)
        border.color: Qt.rgba(badgeColor.r, badgeColor.g, badgeColor.b, 0.42)
        border.width: 1
        Text {
            id: pillLbl
            anchors.centerIn: parent
            text: parent.label
            color: parent.badgeColor
            font.pixelSize: 11
            font.bold: true
        }
    }

    component ActionBtn: Rectangle {
        id: ab
        property string text: ""
        property bool primary: false
        property bool danger: false
        signal clicked()
        height: 36
        implicitWidth: abText.implicitWidth + 28
        radius: 9
        opacity: enabled ? 1.0 : 0.48
        color: {
            if (primary) return abMouse.pressed ? Qt.darker(theme.accent, 1.15) : (abMouse.containsMouse ? Qt.lighter(theme.accent, 1.08) : theme.accent)
            if (danger) return abMouse.containsMouse ? Qt.rgba(theme.fail.r, theme.fail.g, theme.fail.b, 0.25) : Qt.rgba(theme.fail.r, theme.fail.g, theme.fail.b, 0.14)
            return abMouse.containsMouse ? theme.cardAlt : theme.card
        }
        border.width: primary ? 0 : 1
        border.color: danger ? theme.fail : theme.border
        Behavior on color { ColorAnimation { duration: 110 } }
        Text {
            id: abText
            anchors.centerIn: parent
            text: ab.text
            font.pixelSize: 13
            font.bold: ab.primary
            color: ab.primary ? theme.accentFg : (ab.danger ? theme.fail : theme.text)
        }
        MouseArea {
            id: abMouse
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

        // Sidebar
        Rectangle {
            Layout.fillHeight: true
            Layout.preferredWidth: 232
            color: theme.sidebar

            Rectangle {
                anchors.right: parent.right
                anchors.top: parent.top
                anchors.bottom: parent.bottom
                width: 1
                color: theme.border
            }

            ColumnLayout {
                anchors.fill: parent
                anchors.margins: 16
                spacing: 8

                // Brand
                RowLayout {
                    Layout.fillWidth: true
                    spacing: 10
                    Layout.bottomMargin: 8

                    Rectangle {
                        width: 36; height: 36; radius: 10
                        color: Qt.rgba(theme.accent.r, theme.accent.g, theme.accent.b, 0.18)
                        border.color: theme.accent
                        border.width: 1
                        Text {
                            anchors.centerIn: parent
                            text: "KS"
                            color: theme.accent
                            font.bold: true
                            font.pixelSize: 14
                        }
                    }

                    ColumnLayout {
                        spacing: 1
                        Text {
                            text: "kscheck"
                            color: theme.text
                            font.bold: true
                            font.pixelSize: 17
                        }
                        Text {
                            text: "v" + backend.version + " · Steam & Proton"
                            color: theme.muted
                            font.pixelSize: 11
                        }
                    }
                }

                Repeater {
                    model: [
                        { idx: 0, label: "Przeglad" },
                        { idx: 1, label: "Gry i manifesty" },
                        { idx: 2, label: "Auto-Naprawa" },
                        { idx: 3, label: "Testy na zywo" },
                        { idx: 4, label: "Brak .exe" },
                        { idx: 5, label: "Auto-Konfiguracja" },
                        { idx: 6, label: "Logi i pomoc" }
                    ]
                    delegate: Rectangle {
                        Layout.fillWidth: true
                        height: 39
                        radius: 9
                        readonly property bool active: win.currentPage === modelData.idx
                        color: active ? Qt.rgba(theme.accent.r, theme.accent.g, theme.accent.b, 0.16) : (navMa.containsMouse ? theme.card : "transparent")
                        border.width: active ? 1 : 0
                        border.color: Qt.rgba(theme.accent.r, theme.accent.g, theme.accent.b, 0.45)

                        Rectangle {
                            visible: active
                            width: 3; height: 18; radius: 2
                            anchors.left: parent.left
                            anchors.leftMargin: 6
                            anchors.verticalCenter: parent.verticalCenter
                            color: theme.accent
                        }

                        Text {
                            anchors.verticalCenter: parent.verticalCenter
                            anchors.left: parent.left
                            anchors.leftMargin: 18
                            text: modelData.label
                            font.pixelSize: 13
                            font.bold: active
                            color: active ? theme.accent : theme.text
                        }

                        MouseArea {
                            id: navMa
                            anchors.fill: parent
                            hoverEnabled: true
                            cursorShape: Qt.PointingHandCursor
                            onClicked: {
                                win.currentPage = modelData.idx
                                win.selectedGame = null
                            }
                        }
                    }
                }

                Item { Layout.fillHeight: true }

                // Environment Card in Sidebar
                Card {
                    Layout.fillWidth: true
                    implicitHeight: envCol.implicitHeight + 22
                    ColumnLayout {
                        id: envCol
                        anchors.fill: parent
                        anchors.margins: 11
                        spacing: 5
                        Text {
                            text: (reportData.env && reportData.env.distro_name) ? reportData.env.distro_name : "Linux"
                            color: theme.text
                            font.bold: true
                            font.pixelSize: 12
                            elide: Text.ElideRight
                            Layout.fillWidth: true
                        }
                        Text {
                            text: ((reportData.env && reportData.env.desktop) ? reportData.env.desktop : "?") + " · " + ((reportData.env && reportData.env.session_type) ? reportData.env.session_type : "?")
                            color: theme.muted
                            font.pixelSize: 11
                        }
                        RowLayout {
                            spacing: 6
                            Layout.topMargin: 3
                            Rectangle {
                                width: 8; height: 8; radius: 4
                                color: reportData.steam_running ? theme.warn : theme.ok
                            }
                            Text {
                                text: reportData.steam_running ? "Steam uruchomiony" : "Steam zamkniety"
                                color: theme.muted
                                font.pixelSize: 11
                            }
                        }
                    }
                }

                // DRY-RUN toggle
                Rectangle {
                    Layout.fillWidth: true
                    height: 36
                    radius: 9
                    color: backend.dryRun ? Qt.rgba(theme.warn.r, theme.warn.g, theme.warn.b, 0.16) : theme.card
                    border.width: 1
                    border.color: backend.dryRun ? theme.warn : theme.border
                    RowLayout {
                        anchors.fill: parent
                        anchors.leftMargin: 12
                        anchors.rightMargin: 12
                        Text {
                            text: backend.dryRun ? "Tryb DRY-RUN: ON" : "Tryb DRY-RUN: OFF"
                            color: backend.dryRun ? theme.warn : theme.muted
                            font.pixelSize: 12
                            font.bold: backend.dryRun
                            Layout.fillWidth: true
                        }
                        Rectangle {
                            width: 10; height: 10; radius: 5
                            color: backend.dryRun ? theme.warn : theme.border
                        }
                    }
                    MouseArea {
                        anchors.fill: parent
                        cursorShape: Qt.PointingHandCursor
                        onClicked: backend.setDryRun(!backend.dryRun)
                    }
                }
            }
        }

        // Content Area + Bottom Progress Strip
        ColumnLayout {
            Layout.fillWidth: true
            Layout.fillHeight: true
            spacing: 0

            // Top Action Bar
            Rectangle {
                Layout.fillWidth: true
                height: 62
                color: theme.bg
                Rectangle {
                    anchors.bottom: parent.bottom
                    anchors.left: parent.left
                    anchors.right: parent.right
                    height: 1
                    color: theme.border
                }
                RowLayout {
                    anchors.fill: parent
                    anchors.leftMargin: 24
                    anchors.rightMargin: 24
                    spacing: 12

                    Text {
                        text: [
                            "Przeglad systemu",
                            "Gry i manifesty",
                            "Auto-Naprawa i sudo/pkexec",
                            "Aktywne testy GPU i Steam",
                            "Diagnostyka Missing game executable",
                            "Auto-Konfiguracja i KDE",
                            "Logi i encyklopedia"
                        ][win.currentPage]
                        color: theme.text
                        font.bold: true
                        font.pixelSize: 18
                        Layout.fillWidth: true
                    }

                    ActionBtn {
                        text: "Skanuj ponownie"
                        enabled: !backend.busy
                        onClicked: backend.scan()
                    }
                    ActionBtn {
                        text: "Uruchom testy"
                        enabled: !backend.busy
                        onClicked: {
                            win.currentPage = 3
                            backend.runAllTests()
                        }
                    }
                    ActionBtn {
                        text: "Napraw wszystko"
                        primary: true
                        enabled: !backend.busy
                        onClicked: {
                            var fx = reportData.fixes || { empty_download_dirs: [], incomplete_compatdirs: [], validate_ids: [] }
                            openConfirm(
                                "Auto-Naprawa wszystkiego",
                                "Wykona bezpieczne naprawy uzytkownika:\n" +
                                "• Puste downloading/: " + (fx.empty_download_dirs || []).length + "\n" +
                                "• Niepelne compatdata/ (.bak): " + (fx.incomplete_compatdirs || []).length + "\n" +
                                "• Weryfikacje Steam: " + (fx.validate_ids || []).length + "\n\n" +
                                (backend.dryRun ? "TRYB DRY-RUN: zadne pliki nie zostana zmienione." : "Zapisy gier oraz AppID 480 nie sa usuwane ani dotykane."),
                                "",
                                function() {
                                    win.currentPage = 2
                                    backend.runFixAll(true, true, true, false, false)
                                }
                            )
                        }
                    }
                }
            }

            // Active Page Stack
            StackLayout {
                Layout.fillWidth: true
                Layout.fillHeight: true
                currentIndex: win.currentPage

                // === PAGE 0: DASHBOARD ===
                ScrollView {
                    clip: true
                    contentWidth: availableWidth
                    ColumnLayout {
                        width: parent.width
                        spacing: 18

                        Item { height: 10 }

                        // Hero row: Gauge + KPIs
                        RowLayout {
                            Layout.fillWidth: true
                            Layout.leftMargin: 24
                            Layout.rightMargin: 24
                            spacing: 16

                            Card {
                                Layout.preferredWidth: 270
                                height: 184
                                RowLayout {
                                    anchors.fill: parent
                                    anchors.margins: 18
                                    spacing: 16

                                    Item {
                                        width: 112; height: 112
                                        Shape {
                                            anchors.fill: parent
                                            preferredRendererType: Shape.CurveRenderer
                                            ShapePath {
                                                fillColor: "transparent"
                                                strokeColor: theme.border
                                                strokeWidth: 10
                                                capStyle: ShapePath.RoundCap
                                                PathAngleArc { centerX: 56; centerY: 56; radiusX: 46; radiusY: 46; startAngle: -90; sweepAngle: 360 }
                                            }
                                            ShapePath {
                                                fillColor: "transparent"
                                                strokeColor: win.scoreColor(reportData.health_score || 0)
                                                strokeWidth: 10
                                                capStyle: ShapePath.RoundCap
                                                PathAngleArc {
                                                    centerX: 56; centerY: 56; radiusX: 46; radiusY: 46; startAngle: -90
                                                    sweepAngle: Math.max(2, (reportData.health_score || 0) * 3.6)
                                                }
                                            }
                                        }
                                        Column {
                                            anchors.centerIn: parent
                                            Text {
                                                anchors.horizontalCenter: parent.horizontalCenter
                                                text: String(reportData.health_score || 0)
                                                color: theme.text
                                                font.bold: true
                                                font.pixelSize: 28
                                            }
                                            Text {
                                                anchors.horizontalCenter: parent.horizontalCenter
                                                text: "/ 100"
                                                color: theme.muted
                                                font.pixelSize: 11
                                            }
                                        }
                                    }

                                    ColumnLayout {
                                        spacing: 6
                                        Pill {
                                            label: (reportData.cnt_fail > 0) ? "BLAD" : ((reportData.cnt_warn > 0) ? "UWAGA" : "ZDROWY")
                                            badgeColor: win.scoreColor(reportData.health_score || 0)
                                        }
                                        Text {
                                            text: "Stan Steam"
                                            color: theme.text
                                            font.bold: true
                                            font.pixelSize: 15
                                        }
                                        Text {
                                            text: "OK: " + (reportData.cnt_ok || 0) + "\nUwagi: " + (reportData.cnt_warn || 0) + "\nBledy: " + (reportData.cnt_fail || 0)
                                            color: theme.muted
                                            font.pixelSize: 12
                                        }
                                    }
                                }
                            }

                            GridLayout {
                                Layout.fillWidth: true
                                columns: 2
                                rowSpacing: 14
                                columnSpacing: 14

                                Repeater {
                                    model: {
                                        var fx = reportData.fixes || { empty_download_dirs: [], incomplete_compatdirs: [], validate_ids: [] }
                                        var autoCnt = (fx.empty_download_dirs || []).length + (fx.incomplete_compatdirs || []).length + (fx.validate_ids || []).length
                                        var privCnt = privFixes.filter(function(f) { return f.needed }).length
                                        return [
                                            { label: "Biblioteki Steam", value: String((reportData.libraries || []).length), sub: "Steam: " + (reportData.steam_mode || "brak"), color: theme.accent },
                                            { label: "Zainstalowane gry", value: String((reportData.games || []).length), sub: "Protonow: " + ((reportData.compat_tools || []).length + ((reportData.env && reportData.env.custom_proton_tools) ? reportData.env.custom_proton_tools.length : 0)), color: theme.ok },
                                            { label: "Gotowe auto-naprawy", value: String(autoCnt), sub: "Bez hasla (odwracalne)", color: autoCnt > 0 ? theme.warn : theme.ok },
                                            { label: "Naprawy systemowe", value: String(privCnt), sub: "Przez " + (backend.hasPkexec || "sudo"), color: privCnt > 0 ? theme.fail : theme.ok }
                                        ]
                                    }
                                    delegate: Card {
                                        Layout.fillWidth: true
                                        height: 85
                                        ColumnLayout {
                                            anchors.fill: parent
                                            anchors.margins: 14
                                            spacing: 3
                                            Text { text: modelData.label; color: theme.muted; font.pixelSize: 12 }
                                            RowLayout {
                                                spacing: 10
                                                Text { text: modelData.value; color: modelData.color; font.bold: true; font.pixelSize: 24 }
                                                Text { text: modelData.sub; color: theme.muted; font.pixelSize: 11; elide: Text.ElideRight; Layout.fillWidth: true }
                                            }
                                        }
                                    }
                                }
                            }
                        }

                        // Issues List Card
                        Card {
                            Layout.fillWidth: true
                            Layout.leftMargin: 24
                            Layout.rightMargin: 24
                            implicitHeight: issueCol.implicitHeight + 32

                            ColumnLayout {
                                id: issueCol
                                anchors.fill: parent
                                anchors.margins: 16
                                spacing: 10

                                RowLayout {
                                    Layout.fillWidth: true
                                    Text {
                                        text: "Wykryte problemy i zalecenia"
                                        color: theme.text
                                        font.bold: true
                                        font.pixelSize: 15
                                        Layout.fillWidth: true
                                    }
                                    ActionBtn {
                                        text: "Przejdz do naprawy"
                                        onClicked: win.currentPage = 2
                                    }
                                }

                                Repeater {
                                    model: {
                                        var arr = (reportData.issues || []).filter(function(i) { return i.severity === "BLAD" || i.severity === "UWAGA" })
                                        return arr.slice(0, 12)
                                    }
                                    delegate: Rectangle {
                                        Layout.fillWidth: true
                                        implicitHeight: rowI.implicitHeight + 16
                                        radius: 8
                                        color: theme.cardAlt
                                        RowLayout {
                                            id: rowI
                                            anchors.fill: parent
                                            anchors.margins: 8
                                            anchors.leftMargin: 12
                                            spacing: 10
                                            Pill { label: modelData.severity; badgeColor: win.statusColor(modelData.severity) }
                                            ColumnLayout {
                                                Layout.fillWidth: true
                                                spacing: 2
                                                Text { text: modelData.message; color: theme.text; font.pixelSize: 12; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                                Text { visible: !!modelData.remediation; text: modelData.remediation || ""; color: theme.muted; font.pixelSize: 11; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                            }
                                            ActionBtn {
                                                visible: !!modelData.appid && modelData.appid !== "480"
                                                text: "Zweryfikuj"
                                                height: 30
                                                onClicked: backend.validateGame(modelData.appid)
                                            }
                                        }
                                    }
                                }

                                Text {
                                    visible: ((reportData.issues || []).filter(function(i) { return i.severity === "BLAD" || i.severity === "UWAGA" })).length === 0
                                    text: "Brak wykrytych bledow ani ostrzezen — konfiguracja Steam / Proton wyglada zdrowo."
                                    color: theme.ok
                                    font.pixelSize: 13
                                }
                            }
                        }

                        // Libraries quick strip
                        Card {
                            Layout.fillWidth: true
                            Layout.leftMargin: 24
                            Layout.rightMargin: 24
                            Layout.bottomMargin: 24
                            implicitHeight: libCol.implicitHeight + 32
                            ColumnLayout {
                                id: libCol
                                anchors.fill: parent
                                anchors.margins: 16
                                spacing: 10
                                Text { text: "Biblioteki Steam i dyski"; color: theme.text; font.bold: true; font.pixelSize: 15 }
                                Repeater {
                                    model: reportData.libraries || []
                                    delegate: ColumnLayout {
                                        Layout.fillWidth: true
                                        spacing: 4
                                        RowLayout {
                                            Layout.fillWidth: true
                                            Pill { label: modelData.status; badgeColor: win.statusColor(modelData.status) }
                                            Text { text: modelData.path; color: theme.text; font.pixelSize: 12; font.family: "monospace"; Layout.fillWidth: true; elide: Text.ElideMiddle }
                                            Text { text: (modelData.fstype || "?") + " · wolne " + win.fmtBytes(modelData.free_bytes); color: theme.muted; font.pixelSize: 12 }
                                        }
                                        Rectangle {
                                            Layout.fillWidth: true
                                            height: 6
                                            radius: 3
                                            color: theme.border
                                            Rectangle {
                                                width: parent.width * Math.min(1, Math.max(0, (modelData.used_pct || 0) / 100))
                                                height: parent.height
                                                radius: 3
                                                color: (modelData.used_pct || 0) > 90 ? theme.fail : ((modelData.used_pct || 0) > 78 ? theme.warn : theme.accent)
                                            }
                                        }
                                    }
                                }
                            }
                        }
                    }
                }

                // === PAGE 1: GAMES ===
                RowLayout {
                    spacing: 0
                    ColumnLayout {
                        Layout.fillWidth: true
                        Layout.fillHeight: true
                        Layout.margins: 20
                        spacing: 12

                        RowLayout {
                            Layout.fillWidth: true
                            spacing: 10
                            TextField {
                                Layout.fillWidth: true
                                placeholderText: "Szukaj gry lub AppID..."
                                color: theme.text
                                placeholderTextColor: theme.muted
                                background: Rectangle { color: theme.card; border.color: theme.border; border.width: 1; radius: 9 }
                                leftPadding: 12; rightPadding: 12; implicitHeight: 36
                                onTextChanged: win.gameSearch = text
                            }
                            Repeater {
                                model: [
                                    { id: "ALL", lbl: "Wszystkie" },
                                    { id: "BLAD", lbl: "Bledy" },
                                    { id: "UWAGA", lbl: "Uwagi" },
                                    { id: "OK", lbl: "OK" },
                                    { id: "TOOLS", lbl: "Protony" }
                                ]
                                delegate: ActionBtn {
                                    text: modelData.lbl
                                    primary: win.gameFilter === modelData.id
                                    height: 36
                                    onClicked: win.gameFilter = modelData.id
                                }
                            }
                        }

                        Card {
                            Layout.fillWidth: true
                            Layout.fillHeight: true
                            clip: true
                            ListView {
                                anchors.fill: parent
                                anchors.margins: 8
                                spacing: 6
                                clip: true
                                model: win.filteredGames()
                                ScrollBar.vertical: ScrollBar { policy: ScrollBar.AsNeeded }
                                delegate: Rectangle {
                                    width: ListView.view.width
                                    height: 54
                                    radius: 8
                                    readonly property bool isSel: win.selectedGame && win.selectedGame.appid === modelData.appid
                                    color: isSel ? Qt.rgba(theme.accent.r, theme.accent.g, theme.accent.b, 0.16) : (gMa.containsMouse ? theme.cardAlt : "transparent")
                                    border.width: isSel ? 1 : 0
                                    border.color: theme.accent
                                    RowLayout {
                                        anchors.fill: parent
                                        anchors.leftMargin: 12
                                        anchors.rightMargin: 12
                                        spacing: 12
                                        Pill { label: modelData.status; badgeColor: win.statusColor(modelData.status) }
                                        ColumnLayout {
                                            Layout.fillWidth: true
                                            spacing: 1
                                            Text { text: modelData.name; color: theme.text; font.bold: true; font.pixelSize: 13; elide: Text.ElideRight; Layout.fillWidth: true }
                                            Text { text: "AppID " + modelData.appid + " · " + (modelData.state_desc || "?"); color: theme.muted; font.pixelSize: 11; elide: Text.ElideRight; Layout.fillWidth: true }
                                        }
                                        Text { text: win.fmtBytes(modelData.size_on_disk); color: theme.muted; font.pixelSize: 12; font.family: "monospace" }
                                    }
                                    MouseArea {
                                        id: gMa
                                        anchors.fill: parent
                                        hoverEnabled: true
                                        cursorShape: Qt.PointingHandCursor
                                        onClicked: win.selectedGame = modelData
                                    }
                                }
                            }
                        }
                    }

                    // Slide-over Game Detail Drawer
                    Rectangle {
                        visible: win.selectedGame !== null
                        Layout.fillHeight: true
                        Layout.preferredWidth: 340
                        color: theme.sidebar
                        Rectangle { anchors.left: parent.left; anchors.top: parent.top; anchors.bottom: parent.bottom; width: 1; color: theme.border }
                        ScrollView {
                            anchors.fill: parent
                            contentWidth: availableWidth
                            ColumnLayout {
                                width: parent.width
                                spacing: 10
                                Item { height: 14 }
                                RowLayout {
                                    Layout.fillWidth: true
                                    Layout.leftMargin: 16; Layout.rightMargin: 16
                                    Text { text: win.selectedGame ? win.selectedGame.name : ""; color: theme.text; font.bold: true; font.pixelSize: 16; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                    ActionBtn { text: "X"; height: 30; implicitWidth: 34; onClicked: win.selectedGame = null }
                                }
                                ColumnLayout {
                                    Layout.fillWidth: true
                                    Layout.leftMargin: 16; Layout.rightMargin: 16
                                    spacing: 6
                                    Pill { visible: win.selectedGame !== null; label: win.selectedGame ? win.selectedGame.status : ""; badgeColor: win.selectedGame ? win.statusColor(win.selectedGame.status) : theme.ok }
                                    Text { text: win.selectedGame ? ("AppID: " + win.selectedGame.appid) : ""; color: theme.muted; font.pixelSize: 12; font.family: "monospace" }
                                    Text { text: win.selectedGame ? ("Stan: " + win.selectedGame.state_desc) : ""; color: theme.text; font.pixelSize: 12; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                    Text { text: win.selectedGame ? ("Rozmiar: " + win.fmtBytes(win.selectedGame.size_on_disk)) : ""; color: theme.text; font.pixelSize: 12 }
                                    Text { text: win.selectedGame ? ("Katalog:\n" + (win.selectedGame.game_path || "-")) : ""; color: theme.muted; font.pixelSize: 11; font.family: "monospace"; wrapMode: Text.WrapAnywhere; Layout.fillWidth: true }
                                    Text { text: win.selectedGame ? ("compatdata:\n" + (win.selectedGame.compat_path || "(brak)")) : ""; color: theme.muted; font.pixelSize: 11; font.family: "monospace"; wrapMode: Text.WrapAnywhere; Layout.fillWidth: true }
                                    Text {
                                        visible: win.selectedGame && win.selectedGame.issues && win.selectedGame.issues.length > 0
                                        text: win.selectedGame && win.selectedGame.issues ? ("Uwagi:\n" + win.selectedGame.issues.join("\n")) : ""
                                        color: theme.warn
                                        font.pixelSize: 11
                                        wrapMode: Text.WordWrap
                                        Layout.fillWidth: true
                                    }
                                    Item { height: 6 }
                                    ActionBtn {
                                        Layout.fillWidth: true
                                        text: "Zweryfikuj w Steam"
                                        primary: true
                                        enabled: !backend.busy && win.selectedGame && win.selectedGame.appid !== "480"
                                        onClicked: backend.validateGame(win.selectedGame.appid)
                                    }
                                    ActionBtn {
                                        Layout.fillWidth: true
                                        text: "Reset prefiksu Proton (.bak)"
                                        danger: true
                                        enabled: !backend.busy && win.selectedGame && win.selectedGame.appid !== "480" && !!win.selectedGame.compat_path
                                        onClicked: {
                                            var gid = win.selectedGame.appid
                                            openConfirm("Reset prefiksu Proton", "Przeniesc compatdata/" + gid + " do kopii zapasowej .bak_<data>?\nWymaga zamknietego Steam. Zapisy zostana zachowane w kopii.", "", function() {
                                                backend.resetPrefix(gid)
                                            })
                                        }
                                    }
                                    ActionBtn {
                                        Layout.fillWidth: true
                                        text: "Otworz folder gry"
                                        enabled: win.selectedGame && !!win.selectedGame.game_path
                                        onClicked: backend.openFolder(win.selectedGame.game_path)
                                    }
                                }
                            }
                        }
                    }
                }

                // === PAGE 2: AUTO-FIX & PKEXEC ===
                ScrollView {
                    clip: true
                    contentWidth: availableWidth
                    ColumnLayout {
                        width: parent.width
                        spacing: 16

                        Item { height: 6 }

                        // Section A: Safe user fixes
                        Card {
                            Layout.fillWidth: true
                            Layout.leftMargin: 24; Layout.rightMargin: 24
                            implicitHeight: safeCol.implicitHeight + 32
                            ColumnLayout {
                                id: safeCol
                                anchors.fill: parent
                                anchors.margins: 16
                                spacing: 10
                                Text { text: "A. Bezpieczne naprawy uzytkownika (bez hasla, odwracalne)"; color: theme.text; font.bold: true; font.pixelSize: 15 }
                                Text { text: "Skrypt nie usuwa zapisow gier, nie dotyka niepustych downloading/ oraz pomija AppID 480 (Spacewar)."; color: theme.muted; font.pixelSize: 12 }

                                CheckBox { text: "Puste pozostalosci steamapps/downloading/ (" + ((reportData.fixes && reportData.fixes.empty_download_dirs) ? reportData.fixes.empty_download_dirs.length : 0) + ")"; checked: win.fixDl; onToggled: win.fixDl = checked; contentItem: Text { text: parent.text; color: theme.text; leftPadding: 28; verticalAlignment: Text.AlignVCenter; font.pixelSize: 13 } }
                                CheckBox { text: "Niepelne prefiksy compatdata/ -> kopia .bak (" + ((reportData.fixes && reportData.fixes.incomplete_compatdirs) ? reportData.fixes.incomplete_compatdirs.length : 0) + ")"; checked: win.fixCompat; onToggled: win.fixCompat = checked; contentItem: Text { text: parent.text; color: theme.text; leftPadding: 28; verticalAlignment: Text.AlignVCenter; font.pixelSize: 13 } }
                                CheckBox { text: "Oficjalna weryfikacja Steam steam://validate/ (" + ((reportData.fixes && reportData.fixes.validate_ids) ? reportData.fixes.validate_ids.length : 0) + ")"; checked: win.fixValidate; onToggled: win.fixValidate = checked; contentItem: Text { text: parent.text; color: theme.text; leftPadding: 28; verticalAlignment: Text.AlignVCenter; font.pixelSize: 13 } }
                                CheckBox { text: "Odswiez cache Steam (htmlcache, httpcache, appinfo.vdf — wymaga zamknietego Steam)"; checked: win.fixCache; onToggled: win.fixCache = checked; contentItem: Text { text: parent.text; color: theme.text; leftPadding: 28; verticalAlignment: Text.AlignVCenter; font.pixelSize: 13 } }
                                CheckBox { text: "Archiwizuj logi ~/steam-*.log (" + ((reportData.env && reportData.env.proton_logs) ? reportData.env.proton_logs.length : 0) + ")"; checked: win.fixLogs; onToggled: win.fixLogs = checked; contentItem: Text { text: parent.text; color: theme.text; leftPadding: 28; verticalAlignment: Text.AlignVCenter; font.pixelSize: 13 } }

                                RowLayout {
                                    spacing: 10
                                    Layout.topMargin: 6
                                    ActionBtn {
                                        text: backend.dryRun ? "Symuluj wybrane naprawy" : "Wykonaj wybrane naprawy"
                                        primary: true
                                        enabled: !backend.busy
                                        onClicked: backend.runFixAll(win.fixDl, win.fixCompat, win.fixValidate, win.fixCache, win.fixLogs)
                                    }
                                    ActionBtn {
                                        text: backend.dryRun ? "Wylacz DRY-RUN" : "Wlacz podglad DRY-RUN"
                                        onClicked: backend.setDryRun(!backend.dryRun)
                                    }
                                }
                            }
                        }

                        // Section B: System privileged fixes (pkexec)
                        Card {
                            Layout.fillWidth: true
                            Layout.leftMargin: 24; Layout.rightMargin: 24
                            implicitHeight: privCol.implicitHeight + 32
                            ColumnLayout {
                                id: privCol
                                anchors.fill: parent
                                anchors.margins: 16
                                spacing: 10
                                RowLayout {
                                    Layout.fillWidth: true
                                    ColumnLayout {
                                        Layout.fillWidth: true
                                        spacing: 2
                                        Text { text: "B. Naprawy systemowe (prosi o haslo przez Polkit / " + (backend.hasPkexec || "sudo") + ")"; color: theme.text; font.bold: true; font.pixelSize: 15 }
                                        Text { text: "Aplikacja nigdy nie dziala jako root — podnosi uprawnienia tylko na czas pojedynczej zatwierdzonej akcji."; color: theme.muted; font.pixelSize: 12 }
                                    }
                                    ActionBtn {
                                        text: "Wykonaj zalecane"
                                        enabled: !backend.busy && privFixes.some(function(f) { return f.needed })
                                        onClicked: openConfirm("Naprawy systemowe (Polkit)", "Uruchomic wszystkie zalecane naprawy systemowe? System poprosi o haslo administratora.", "", function() { backend.runAllNeededPrivilegedFixes() })
                                    }
                                }

                                Repeater {
                                    model: privFixes
                                    delegate: Rectangle {
                                        Layout.fillWidth: true
                                        implicitHeight: pfRow.implicitHeight + 18
                                        radius: 8
                                        color: theme.cardAlt
                                        RowLayout {
                                            id: pfRow
                                            anchors.fill: parent
                                            anchors.margins: 9
                                            anchors.leftMargin: 12
                                            spacing: 12
                                            Pill { label: modelData.needed ? "ZALECANE" : "OPCJONALNE"; badgeColor: modelData.needed ? theme.warn : theme.info }
                                            ColumnLayout {
                                                Layout.fillWidth: true
                                                spacing: 2
                                                Text { text: modelData.title; color: theme.text; font.bold: true; font.pixelSize: 13 }
                                                Text { text: modelData.reason; color: theme.muted; font.pixelSize: 11; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                                Text { text: modelData.preview; color: theme.accent; font.pixelSize: 11; font.family: "monospace"; wrapMode: Text.WrapAnywhere; Layout.fillWidth: true }
                                            }
                                            ActionBtn {
                                                text: "Uruchom"
                                                enabled: !backend.busy
                                                onClicked: openConfirm(modelData.title, modelData.reason, modelData.preview, function() { backend.runPrivilegedFixById(modelData.id) })
                                            }
                                        }
                                    }
                                }
                                Text {
                                    visible: privFixes.length === 0
                                    text: "Wszystkie parametry systemowe i pakiety sa juz optymalnie skonfigurowane."
                                    color: theme.ok
                                    font.pixelSize: 12
                                }
                            }
                        }

                        // Live Activity Console
                        Card {
                            Layout.fillWidth: true
                            Layout.leftMargin: 24; Layout.rightMargin: 24; Layout.bottomMargin: 24
                            height: 220
                            ColumnLayout {
                                anchors.fill: parent
                                anchors.margins: 14
                                spacing: 8
                                RowLayout {
                                    Layout.fillWidth: true
                                    Text { text: "Dziennik akcji na zywo"; color: theme.text; font.bold: true; font.pixelSize: 13; Layout.fillWidth: true }
                                    ActionBtn { text: "Wyczysc"; height: 28; onClicked: { win.activityLog = []; backend.clearActivityLog() } }
                                }
                                ListView {
                                    Layout.fillWidth: true
                                    Layout.fillHeight: true
                                    clip: true
                                    model: win.activityLog
                                    onCountChanged: positionViewAtEnd()
                                    ScrollBar.vertical: ScrollBar { policy: ScrollBar.AsNeeded }
                                    delegate: Text {
                                        width: ListView.view.width
                                        text: "[" + modelData.ts + "] [" + modelData.sev + "] " + modelData.msg
                                        color: win.statusColor(modelData.sev)
                                        font.family: "monospace"
                                        font.pixelSize: 11
                                        wrapMode: Text.WrapAnywhere
                                    }
                                }
                            }
                        }
                    }
                }

                // === PAGE 3: LIVE TESTS ===
                ScrollView {
                    clip: true
                    contentWidth: availableWidth
                    ColumnLayout {
                        width: parent.width
                        spacing: 16
                        Item { height: 6 }
                        RowLayout {
                            Layout.fillWidth: true
                            Layout.leftMargin: 24; Layout.rightMargin: 24
                            Text {
                                text: "Prawdziwe testy GPU (Vulkan / OpenGL), uprawnien zapisu, KDE/Wayland/Audio, limitow i sieci Steam."
                                color: theme.muted
                                font.pixelSize: 13
                                Layout.fillWidth: true
                            }
                            ActionBtn {
                                text: "Uruchom wszystkie testy"
                                primary: true
                                enabled: !backend.busy
                                onClicked: backend.runAllTests()
                            }
                        }
                        GridLayout {
                            Layout.fillWidth: true
                            Layout.leftMargin: 24; Layout.rightMargin: 24; Layout.bottomMargin: 24
                            columns: 2
                            rowSpacing: 14
                            columnSpacing: 14
                            Repeater {
                                model: testResults
                                delegate: Card {
                                    Layout.fillWidth: true
                                    implicitHeight: tcCol.implicitHeight + 28
                                    ColumnLayout {
                                        id: tcCol
                                        anchors.fill: parent
                                        anchors.margins: 14
                                        spacing: 6
                                        RowLayout {
                                            Layout.fillWidth: true
                                            Text { text: modelData.name; color: theme.text; font.bold: true; font.pixelSize: 14; Layout.fillWidth: true }
                                            Pill { label: modelData.status; badgeColor: win.statusColor(modelData.status) }
                                        }
                                        Text { text: modelData.summary; color: theme.accent; font.pixelSize: 12; font.bold: true; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                        Text { text: modelData.details; color: theme.muted; font.pixelSize: 11; font.family: "monospace"; wrapMode: Text.WrapAnywhere; Layout.fillWidth: true }
                                    }
                                }
                            }
                        }
                        Text {
                            visible: testResults.length === 0
                            Layout.leftMargin: 24
                            text: "Kliknij 'Uruchom wszystkie testy', aby wykonac diagnostyke na zywo."
                            color: theme.muted
                            font.pixelSize: 13
                        }
                    }
                }

                // === PAGE 4: MISSING EXE ===
                ScrollView {
                    clip: true
                    contentWidth: availableWidth
                    ColumnLayout {
                        width: parent.width
                        spacing: 16
                        Item { height: 6 }
                        Card {
                            Layout.fillWidth: true
                            Layout.leftMargin: 24; Layout.rightMargin: 24
                            implicitHeight: exCol.implicitHeight + 32
                            ColumnLayout {
                                id: exCol
                                anchors.fill: parent
                                anchors.margins: 16
                                spacing: 10
                                Text { text: "Wklej pelna sciezke z komunikatu 'Missing game executable'"; color: theme.text; font.bold: true; font.pixelSize: 15 }
                                RowLayout {
                                    Layout.fillWidth: true
                                    spacing: 10
                                    TextField {
                                        id: exeInput
                                        Layout.fillWidth: true
                                        placeholderText: "/home/user/.local/share/Steam/steamapps/common/Sniper Elite 4/Launcher/SniperElite4.exe"
                                        color: theme.text
                                        placeholderTextColor: theme.muted
                                        font.family: "monospace"
                                        background: Rectangle { color: theme.cardAlt; border.color: theme.border; border.width: 1; radius: 9 }
                                        leftPadding: 12; rightPadding: 12; implicitHeight: 38
                                        onAccepted: backend.checkMissingExe(text)
                                    }
                                    ActionBtn {
                                        text: "Diagnozuj"
                                        primary: true
                                        enabled: !backend.busy
                                        onClicked: backend.checkMissingExe(exeInput.text)
                                    }
                                }
                            }
                        }

                        Card {
                            visible: Boolean(exeResult && exeResult.findings && exeResult.findings.length > 0)
                            Layout.fillWidth: true
                            Layout.leftMargin: 24; Layout.rightMargin: 24; Layout.bottomMargin: 24
                            implicitHeight: resCol.implicitHeight + 32
                            ColumnLayout {
                                id: resCol
                                anchors.fill: parent
                                anchors.margins: 16
                                spacing: 8
                                Repeater {
                                    model: (exeResult && exeResult.findings) ? exeResult.findings : []
                                    delegate: RowLayout {
                                        Layout.fillWidth: true
                                        spacing: 10
                                        Pill { label: modelData[0]; badgeColor: win.statusColor(modelData[0]) }
                                        Text { text: modelData[1]; color: theme.text; font.pixelSize: 12; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                                    }
                                }
                                ActionBtn {
                                    visible: Boolean(exeResult && exeResult.matched_appid)
                                    text: "Zweryfikuj w Steam (AppID " + (exeResult.matched_appid || "") + ")"
                                    primary: true
                                    Layout.topMargin: 8
                                    onClicked: backend.validateGame(exeResult.matched_appid)
                                }
                                Text {
                                    visible: Boolean(exeResult && exeResult.exe_list && exeResult.exe_list.length > 0)
                                    text: (exeResult && exeResult.exe_list) ? ("Znalezione pliki .exe:\n" + exeResult.exe_list.join("\n")) : ""
                                    color: theme.muted
                                    font.family: "monospace"
                                    font.pixelSize: 11
                                    Layout.topMargin: 6
                                    wrapMode: Text.WrapAnywhere
                                    Layout.fillWidth: true
                                }
                            }
                        }
                    }
                }

                // === PAGE 5: AUTO-CONFIG & KDE ===
                ScrollView {
                    clip: true
                    contentWidth: availableWidth
                    ColumnLayout {
                        width: parent.width
                        spacing: 16
                        Item { height: 6 }
                        Card {
                            Layout.fillWidth: true
                            Layout.leftMargin: 24; Layout.rightMargin: 24
                            implicitHeight: cfgCol.implicitHeight + 32
                            ColumnLayout {
                                id: cfgCol
                                anchors.fill: parent
                                anchors.margins: 16
                                spacing: 12
                                RowLayout {
                                    Layout.fillWidth: true
                                    ColumnLayout {
                                        Layout.fillWidth: true
                                        Text { text: "Auto-Konfiguracja kscheck"; color: theme.text; font.bold: true; font.pixelSize: 15 }
                                        Text { text: backend.configPath; color: theme.muted; font.pixelSize: 11; font.family: "monospace" }
                                    }
                                    ActionBtn { text: "Auto-wykryj i zapisz"; primary: true; enabled: !backend.busy; onClicked: backend.runAutoConfig() }
                                }

                                Text { text: "Motyw kolorow:"; color: theme.text; font.pixelSize: 13; font.bold: true }
                                RowLayout {
                                    spacing: 8
                                    Repeater {
                                        model: ["slate", "cachy", "emerald", "amber", "light"]
                                        delegate: ActionBtn {
                                            text: modelData
                                            primary: win.activeTheme === modelData
                                            height: 32
                                            onClicked: {
                                                win.activeTheme = modelData
                                                backend.updateConfigValue("theme", modelData)
                                            }
                                        }
                                    }
                                }

                                CheckBox {
                                    text: "Wysylaj powiadomienia pulpitu (notify-send / kdialog)"
                                    checked: !!configData.notify_on_issues
                                    onToggled: backend.updateConfigValue("notify_on_issues", checked ? "true" : "false")
                                    contentItem: Text { text: parent.text; color: theme.text; leftPadding: 28; verticalAlignment: Text.AlignVCenter; font.pixelSize: 13 }
                                }
                                CheckBox {
                                    text: "Pokazuj jako INFO poprawne pliki steam_appid.txt (zgodne z AppID gry)"
                                    checked: !!configData.show_benign_steam_appid
                                    onToggled: backend.updateConfigValue("show_benign_steam_appid", checked ? "true" : "false")
                                    contentItem: Text { text: parent.text; color: theme.text; leftPadding: 28; verticalAlignment: Text.AlignVCenter; font.pixelSize: 13 }
                                }
                            }
                        }

                        Card {
                            Layout.fillWidth: true
                            Layout.leftMargin: 24; Layout.rightMargin: 24; Layout.bottomMargin: 24
                            implicitHeight: kdeCol.implicitHeight + 32
                            ColumnLayout {
                                id: kdeCol
                                anchors.fill: parent
                                anchors.margins: 16
                                spacing: 12
                                Text { text: "Integracja z KDE Plasma / systemd"; color: theme.text; font.bold: true; font.pixelSize: 15 }
                                RowLayout {
                                    Layout.fillWidth: true
                                    spacing: 12
                                    Text { text: "Skrot w menu aplikacji KDE (kscheck.desktop):"; color: theme.text; font.pixelSize: 13; Layout.fillWidth: true }
                                    Pill { label: backend.desktopInstalled ? "DODANY" : "BRAK"; badgeColor: backend.desktopInstalled ? theme.ok : theme.muted }
                                    ActionBtn { text: backend.desktopInstalled ? "Usun skrot" : "Dodaj do menu KDE"; onClicked: backend.toggleDesktopEntry() }
                                }
                                RowLayout {
                                    Layout.fillWidth: true
                                    spacing: 12
                                    Text { text: "Automatyczny harmonogram sprawdzania (systemd --user, co " + (configData.auto_check_hours || 6) + "h):"; color: theme.text; font.pixelSize: 13; Layout.fillWidth: true }
                                    Pill { label: backend.timerInstalled ? "AKTYWNY" : "WYLACZONY"; badgeColor: backend.timerInstalled ? theme.ok : theme.muted }
                                    ActionBtn { text: backend.timerInstalled ? "Usun timer" : "Wlacz timer"; enabled: !backend.busy; onClicked: backend.toggleTimer() }
                                }
                            }
                        }
                    }
                }

                // === PAGE 6: LOGS & ENCYCLOPEDIA ===
                ColumnLayout {
                    spacing: 12
                    Layout.margins: 20
                    RowLayout {
                        Layout.leftMargin: 24; Layout.rightMargin: 24; Layout.topMargin: 18
                        spacing: 8
                        ActionBtn { text: "Logi i raporty"; primary: win.logSubTab === 0; onClicked: win.logSubTab = 0 }
                        ActionBtn { text: "Encyklopedia bledow"; primary: win.logSubTab === 1; onClicked: win.logSubTab = 1 }
                        Item { Layout.fillWidth: true }
                        ActionBtn { visible: win.logSubTab === 0; text: "Eksportuj raport"; onClicked: backend.exportReport() }
                        ActionBtn { visible: win.logSubTab === 0; text: "Archiwizuj logi"; onClicked: backend.archiveLogs() }
                    }

                    RowLayout {
                        visible: win.logSubTab === 0
                        Layout.fillWidth: true; Layout.fillHeight: true
                        Layout.leftMargin: 24; Layout.rightMargin: 24; Layout.bottomMargin: 24
                        spacing: 14
                        Card {
                            Layout.preferredWidth: 280
                            Layout.fillHeight: true
                            ListView {
                                anchors.fill: parent
                                anchors.margins: 8
                                spacing: 4
                                clip: true
                                model: logsList
                                delegate: Rectangle {
                                    width: ListView.view.width
                                    height: 44
                                    radius: 7
                                    color: lMa.containsMouse ? theme.cardAlt : "transparent"
                                    ColumnLayout {
                                        anchors.fill: parent
                                        anchors.margins: 6
                                        spacing: 1
                                        Text { text: modelData.label; color: theme.text; font.pixelSize: 12; elide: Text.ElideMiddle; Layout.fillWidth: true }
                                        Text { text: modelData.size; color: theme.muted; font.pixelSize: 10 }
                                    }
                                    MouseArea { id: lMa; anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor; onClicked: backend.loadLogFile(modelData.path) }
                                }
                            }
                        }
                        Card {
                            Layout.fillWidth: true
                            Layout.fillHeight: true
                            ColumnLayout {
                                anchors.fill: parent
                                anchors.margins: 12
                                spacing: 8
                                Text { text: win.viewerTitle; color: theme.accent; font.bold: true; font.pixelSize: 13 }
                                ScrollView {
                                    Layout.fillWidth: true; Layout.fillHeight: true
                                    clip: true
                                    TextArea {
                                        readOnly: true
                                        text: win.viewerBody
                                        color: theme.text
                                        font.family: "monospace"
                                        font.pixelSize: 11
                                        wrapMode: Text.WrapAnywhere
                                        background: Rectangle { color: "transparent" }
                                    }
                                }
                            }
                        }
                    }

                    ScrollView {
                        visible: win.logSubTab === 1
                        Layout.fillWidth: true; Layout.fillHeight: true
                        Layout.leftMargin: 24; Layout.rightMargin: 24; Layout.bottomMargin: 24
                        clip: true
                        contentWidth: availableWidth
                        ColumnLayout {
                            width: parent.width
                            spacing: 12
                            Repeater {
                                model: encyclopedia
                                delegate: Card {
                                    Layout.fillWidth: true
                                    implicitHeight: encCol.implicitHeight + 28
                                    ColumnLayout {
                                        id: encCol
                                        anchors.fill: parent
                                        anchors.margins: 14
                                        spacing: 5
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

            // Bottom Progress Bar Strip
            Rectangle {
                Layout.fillWidth: true
                height: 38
                color: theme.sidebar
                Rectangle { anchors.top: parent.top; anchors.left: parent.left; anchors.right: parent.right; height: 1; color: theme.border }
                RowLayout {
                    anchors.fill: parent
                    anchors.leftMargin: 20; anchors.rightMargin: 20
                    spacing: 14
                    Text { text: backend.progressText; color: theme.muted; font.pixelSize: 12; Layout.fillWidth: true; elide: Text.ElideRight }
                    Rectangle {
                        width: 180; height: 7; radius: 4; color: theme.border
                        Rectangle {
                            width: parent.width * backend.progressValue
                            height: parent.height; radius: 4
                            color: backend.busy ? theme.accent : theme.ok
                            Behavior on width { NumberAnimation { duration: 180 } }
                        }
                    }
                }
            }
        }
    }

    // ---- Confirm Modal ----
    Rectangle {
        id: confirmOverlay
        visible: false
        anchors.fill: parent
        color: Qt.rgba(0, 0, 0, 0.58)
        z: 100
        MouseArea { anchors.fill: parent }
        Card {
            width: Math.min(540, parent.width - 60)
            implicitHeight: modCol.implicitHeight + 40
            anchors.centerIn: parent
            ColumnLayout {
                id: modCol
                anchors.fill: parent
                anchors.margins: 20
                spacing: 12
                Text { text: win.modalTitle; color: theme.text; font.bold: true; font.pixelSize: 17; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                Text { text: win.modalBody; color: theme.muted; font.pixelSize: 13; wrapMode: Text.WordWrap; Layout.fillWidth: true }
                Rectangle {
                    visible: !!win.modalCmd
                    Layout.fillWidth: true
                    implicitHeight: cmdTxt.implicitHeight + 16
                    radius: 8
                    color: theme.bg
                    border.color: theme.border; border.width: 1
                    Text { id: cmdTxt; anchors.fill: parent; anchors.margins: 8; text: win.modalCmd; color: theme.accent; font.family: "monospace"; font.pixelSize: 11; wrapMode: Text.WrapAnywhere }
                }
                RowLayout {
                    Layout.alignment: Qt.AlignRight
                    spacing: 10
                    ActionBtn { text: "Anuluj"; onClicked: confirmOverlay.visible = false }
                    ActionBtn {
                        text: "Potwierdz"
                        primary: true
                        onClicked: {
                            confirmOverlay.visible = false
                            if (win.modalCallback) win.modalCallback()
                        }
                    }
                }
            }
        }
    }

    // ---- Toast ----
    Rectangle {
        visible: win.toastVisible
        z: 120
        anchors.right: parent.right
        anchors.bottom: parent.bottom
        anchors.rightMargin: 24
        anchors.bottomMargin: 52
        width: Math.min(440, toastTxt.implicitWidth + 36)
        height: 40
        radius: 10
        color: theme.card
        border.width: 1
        border.color: win.statusColor(win.toastLevel)
        Text {
            id: toastTxt
            anchors.centerIn: parent
            text: win.toastText
            color: theme.text
            font.pixelSize: 12
            elide: Text.ElideRight
            width: Math.min(404, implicitWidth)
        }
    }
}

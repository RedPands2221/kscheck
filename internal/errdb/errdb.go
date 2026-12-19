package errdb

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/RedPands2221/kscheck/internal/types"
)

type Rule struct {
	ID          string
	Category    string // Steam | Proton/Wine | GPU/Vulkan/DX | DLL/Runtime | Dysk/Uprawnienia | Anti-Cheat | Linux Core | Siec/TLS | Audio/Wayland | Silnik gry
	Severity    string // BLAD | UWAGA | INFO
	Title       string
	Keywords    []string // szybki filtr podciagow (male litery) przed wywolaniem regexp
	Pattern     *regexp.Regexp
	Cause       string
	FixSteps    []string
	FixActionID string // validate_game | validate_228980 | repair_runtimes | clean_cache | clean_shaders | reset_prefix | stop_hung | priv:<id>
	FixLabel    string
}

var (
	reHexCode      = regexp.MustCompile(`(?i)\b(0x[0-9a-f]{8})\b`)
	reHexContext   = regexp.MustCompile(`(?i)(hresult|ntstatus|dxgi|d3d|error|err:|fail|status|exception|code|return)`)
	reFaultAddrCtx = regexp.MustCompile(`(?i)(page fault on (?:read|write|execute) access to|instruction at|address)\s+0x[0-9a-f]{8}`)
	reAppIDInLog   = regexp.MustCompile(`(?i)(?:app(?:id)?[\s:=_/-]+|AppID\s+|steam-)(\d{3,8})\b`)
	reEResult      = regexp.MustCompile(`(?i)(?:eresult|steam result|result code|error result)[\s:=]+(\d{1,3})\b`)
	reExitSignal   = regexp.MustCompile(`(?i)(?:exit(?:ed)?(?:\s+with)?(?:\s+code|\s+status)?|signal|return code|status)[\s:=]+(129|13[0-9]|14[0-3]|15[0-9])\b`)
	reMissingDLL   = regexp.MustCompile(`(?i)(?:import_dll|cannot open|not found|missing|failed to load|could not load)[^\n]{0,48}?([a-z0-9_.-]+\.dll)\b`)
	reMissingSO    = regexp.MustCompile(`(?i)(lib[a-z0-9_.+-]+\.so(?:\.\d+)*)[^\n]{0,48}(?:cannot open shared object|not found|no such file)`)
	reSteamLoadErr = regexp.MustCompile(`(?i)application load error\s+([a-z0-9]:\d{5,12})`)
	reHTTPStatus   = regexp.MustCompile(`(?i)\bhttp(?:/\d(?:\.\d)?)?\s+(?:status|code|error)?\s*(4\d\d|5\d\d)\b`)
	reErrnoWord    = regexp.MustCompile(`\b(ENOSPC|EROFS|EACCES|EPERM|ENOENT|EMFILE|ENFILE|ENOMEM|EIO|EXDEV|EBUSY|ETXTBSY|ECONNREFUSED|ECONNRESET|ETIMEDOUT|EADDRINUSE|ENODEV|ENXIO|EHOSTUNREACH|ENETUNREACH|EPIPE|ENOSYS|EDQUOT|EISDIR|ENOTDIR|EINVAL|ECHILD)\b`)
	reSensitive    = regexp.MustCompile(`(?i)(password|passwd|cookie|token|secret|auth(?:orization)?|sessionid|steamguard|ssfn|api[_-]?key|bearer\s+)`)
)

func sanitizeSnippet(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\r", ""))
	if reSensitive.MatchString(s) {
		return "[ukryto — linia zawiera potencjalnie wrazliwe dane]"
	}
	if len(s) > 180 {
		s = s[:177] + "..."
	}
	return s
}

func extractAppID(text, source string) string {
	if m := reAppIDInLog.FindStringSubmatch(text); len(m) == 2 {
		return m[1]
	}
	if m := reAppIDInLog.FindStringSubmatch(source); len(m) == 2 {
		return m[1]
	}
	return ""
}

// Kody Valve EResult (oficjalna specyfikacja Steamworks)
var steamEResults = map[int][2]string{
	1:   {"OK", "Operacja zakonczona pomyslnie."},
	2:   {"Fail", "Ogolny blad klienta lub serwera Steam — sprawdz logi i zweryfikuj pliki."},
	3:   {"NoConnection", "Brak polaczenia z serwerami Steam — sprawdz internet, DNS i zegar systemowy."},
	4:   {"InvalidPassword", "Nieprawidlowe dane logowania lub wygasla sesja Steam."},
	5:   {"InvalidPassword", "Nieprawidlowe haslo lub sesja wygasla — zaloguj sie ponownie w Steam."},
	6:   {"LoggedInElsewhere", "Konto zostalo zalogowane na innym urzadzeniu."},
	7:   {"InvalidProtocolVer", "Nieaktualna wersja klienta Steam — zrestartuj Steam, aby pobral aktualizacje."},
	8:   {"InvalidParam", "Nieprawidlowy parametr wywolania lub opcji uruchamiania gry."},
	9:   {"FileNotFound", "Brakuje pliku gry lub manifestu — uruchom weryfikacje plikow."},
	10:  {"Busy", "Steam lub serwer jest zajety — odczekaj chwile i ponow."},
	11:  {"InvalidState", "Nieprawidlowy stan operacji w kliencie Steam — zrestartuj klienta."},
	12:  {"InvalidName", "Nieprawidlowa nazwa zasobu lub parametru."},
	13:  {"InvalidEmail", "Nieprawidlowy adres e-mail powiazany z kontem."},
	14:  {"DuplicateName", "Konflikt nazwy pliku lub zasobu w Steam."},
	15:  {"AccessDenied", "Odmowa dostepu do pliku lub zasobu — sprawdz uprawnienia i wlasciciela katalogu Steam."},
	16:  {"Timeout", "Przekroczono limit czasu odpowiedzi serwera lub dysku."},
	17:  {"Banned", "Konto lub dostep do uslugi zostal ograniczony."},
	18:  {"AccountNotFound", "Konto nie zostalo znalezione."},
	20:  {"ServiceUnavailable", "Serwery Steam sa chwilowo niedostepne (np. konserwacja we wtorki)."},
	21:  {"NotLoggedOn", "Klient Steam nie jest zalogowany."},
	23:  {"Expired", "Wygasla sesja, token lub bilet autoryzacji Steam."},
	24:  {"InsufficientPrivilege", "Brak uprawnien do operacji (np. blokada zapisu lub brak licencji)."},
	25:  {"LimitExceeded", "Przekroczono limit operacji lub rozmiaru."},
	26:  {"Revoked", "Uprawnienie lub bilet sesji zostaly uniewaznione."},
	27:  {"Expired", "Zasob lub sesja wygasly — zrestartuj Steam."},
	28:  {"AlreadyRedeemed", "Ten zasob/klucz byl juz aktywowany."},
	29:  {"DuplicateRequest", "Zduplikowane zadanie w kolejce Steam."},
	32:  {"Locked", "Zasob lub plik gry jest zablokowany przez inny proces."},
	33:  {"LogonSessionReplaced", "Sesja logowania zostala zastapiona przez inna."},
	34:  {"ConnectFailed", "Polaczenie z serwerem Steam nie powiodlo sie."},
	35:  {"NoConnectionRetry", "Zerwano polaczenie — Steam probuje je wznowic."},
	36:  {"HandshakeFailed", "Nie powiodlo sie bezpieczne uzgodnienie TLS z serwerem Steam."},
	38:  {"DiskFull", "Brak wolnego miejsca na dysku dla pobierania lub shaderow."},
	40:  {"RemoteCallFailed", "Zdalne wywolanie do serwerow Steam nie powiodlo sie."},
	41:  {"PasswordUnset", "Brak ustawionych danych logowania."},
	43:  {"AccountLockedDown", "Konto jest chwilowo zablokowane ze wzgledow bezpieczenstwa."},
	44:  {"Cancelled", "Operacja zostala anulowana."},
	45:  {"DataCorruption", "Wykryto uszkodzone dane pobierania lub pliku gry — zweryfikuj pliki."},
	50:  {"IOFailure", "Blad wejscia/wyjscia dysku (I/O) — sprawdz stan dysku i kabel/SMART."},
	53:  {"DiskFull", "Zapis przerwany — brak miejsca lub limit zapisu."},
	54:  {"DiskReadFailure", "Blad odczytu z dysku — sprawdz system plikow i SMART."},
	55:  {"DiskWriteFailure", "Blad zapisu na dysku — sprawdz miejsce, flagi ro/noexec oraz wlasciciela."},
	56:  {"MissingItem", "Nie znaleziono wymaganego elementu w kolejce lub bibliotece Steam."},
	63:  {"AccountLogonDenied", "Odmowa logowania (np. wymagany Steam Guard)."},
	65:  {"InvalidSteamID", "Nieprawidlowy identyfikator sesji lub konta."},
	72:  {"InvalidLoginAuthCode", "Nieprawidlowy kod Steam Guard."},
	79:  {"RateLimitExceeded", "Zbyt wiele zapytan — odczekaj kilka minut."},
	84:  {"RateLimitExceeded", "Zbyt wiele zapytan do serwerow Steam — odczekaj kilka minut."},
	93:  {"AccountLoginDeniedThrottle", "Tymczasowa blokada logowania po zbyt wielu probach."},
	105: {"InsufficientDiskSpace", "Za malo miejsca na dysku na aktualizacje."},
	106: {"ParentalControlRestricted", "Dostep ograniczony przez kontrole rodzicielska / widok rodzinny."},
	107: {"DiskReadError", "Blad odczytu z dysku podczas aktualizacji gry."},
	114: {"TryAnotherCM", "Serwer polaczeniowy Steam niedostepny — Steam sprobuje innego."},
}

// Nazwane kody HRESULT / DXGI / Direct3D
var namedHRESULT = map[uint32][3]string{
	0x80004001: {"E_NOTIMPL", "GPU/Vulkan/DX", "Niezaimplementowana funkcja API (sprawdz wersje Proton / DXVK / VKD3D)."},
	0x80004002: {"E_NOINTERFACE", "DLL/Runtime", "Brak wymaganego interfejsu COM/DirectX — zweryfikuj Redist 228980."},
	0x80004003: {"E_POINTER", "Proton/Wine", "Nieprawidlowy wskaznik w wywolaniu COM/DirectX."},
	0x80004004: {"E_ABORT", "Proton/Wine", "Operacja COM/DirectX zostala przerwana."},
	0x80004005: {"E_FAIL", "Proton/Wine", "Ogolny blad wykonania COM/DirectX — sprawdz PROTON_LOG=1."},
	0x80040154: {"REGDB_E_CLASSNOTREG", "DLL/Runtime", "Klasa COM nie jest zarejestrowana w prefiksie Proton — sprawdz Redist 228980 lub reset prefiksu."},
	0x80070002: {"ERROR_FILE_NOT_FOUND", "Steam", "Nie znaleziono pliku gry — uruchom weryfikacje spojnosci plikow."},
	0x80070003: {"ERROR_PATH_NOT_FOUND", "Steam", "Nie znaleziono katalogu lub sciezki gry (sprawdz case-sensitivity na ext4/btrfs)."},
	0x80070005: {"E_ACCESSDENIED", "Dysk/Uprawnienia", "Odmowa dostepu — sprawdz uprawnienia katalogu Steam i compatdata."},
	0x8007000e: {"E_OUTOFMEMORY", "Linux Core", "Zabraklo pamieci RAM / VRAM lub zbyt niskie vm.max_map_count."},
	0x80070020: {"ERROR_SHARING_VIOLATION", "Steam", "Plik jest zablokowany przez inny proces (wiszacy Wine/Proton lub gra)."},
	0x80070057: {"E_INVALIDARG", "GPU/Vulkan/DX", "Nieprawidlowy argument wywolania graficznego/API."},
	0x80070070: {"ERROR_DISK_FULL", "Dysk/Uprawnienia", "Brak wolnego miejsca na dysku."},
	0x8007007e: {"ERROR_MOD_NOT_FOUND", "DLL/Runtime", "Brak biblioteki DLL — zweryfikuj Steamworks Redist 228980 lub resetuj prefiks."},
	0x800700aa: {"ERROR_BUSY", "Proton/Wine", "Zasob jest zajety przez inny proces lub watek."},
	0x800700c1: {"ERROR_BAD_EXE_FORMAT", "DLL/Runtime", "Niezgodna architektura 32/64-bit pliku wykonywalnego lub DLL."},
	0x80070241: {"ERROR_INVALID_IMAGE_HASH", "Anti-Cheat", "Blad podpisu pliku wykonywalnego lub biblioteki (czesto uszkodzony plik gry)."},
	0x80070490: {"ERROR_NOT_FOUND", "DLL/Runtime", "Nie znaleziono wymaganego elementu systemowego w prefiksie Proton."},
	0x800706ba: {"RPC_S_SERVER_UNAVAILABLE", "Proton/Wine", "Usluga RPC wewnatrz Wine/prefiksu nie odpowiada."},
	0x8876017c: {"D3DERR_OUTOFVIDEOMEMORY", "GPU/Vulkan/DX", "Brak pamieci VRAM dla Direct3D — obniz tekstury/rozdzielczosc."},
	0x88760868: {"D3DERR_DEVICELOST", "GPU/Vulkan/DX", "Utracono urzadzenie Direct3D — sprawdz sterownik GPU i pamiec shaderow."},
	0x88760869: {"D3DERR_DEVICENOTRESET", "GPU/Vulkan/DX", "Urzadzenie Direct3D nie zostalo zresetowane po zmianie trybu okna/fullscreen."},
	0x8876086a: {"D3DERR_NOTAVAILABLE", "GPU/Vulkan/DX", "Funkcja Direct3D niedostepna — sprawdz wersje DXVK/sterownik Vulkan."},
	0x8876086c: {"D3DERR_INVALIDCALL", "GPU/Vulkan/DX", "Nieprawidlowe wywolanie D3D9 — przetestuj inna wersje Protona / DXVK."},
	0x887a0001: {"DXGI_ERROR_INVALID_CALL", "GPU/Vulkan/DX", "Nieprawidlowe wywolanie DXGI — zaktualizuj Mesa/NVIDIA lub zmien Proton."},
	0x887a0002: {"DXGI_ERROR_NOT_FOUND", "GPU/Vulkan/DX", "DXGI nie znalazlo wymaganego adaptera lub wyjscia GPU."},
	0x887a0004: {"DXGI_ERROR_UNSUPPORTED", "GPU/Vulkan/DX", "Karta/sterownik nie obsluguje wymaganej funkcji DirectX/Vulkan."},
	0x887a0005: {"DXGI_ERROR_DEVICE_REMOVED", "GPU/Vulkan/DX", "Sterownik GPU zresetowal karte (VRAM / shader / overclock / bug DXVK/VKD3D)."},
	0x887a0006: {"DXGI_ERROR_DEVICE_HUNG", "GPU/Vulkan/DX", "Karta graficzna przestala odpowiadac (GPU hang / timeout)."},
	0x887a0007: {"DXGI_ERROR_DEVICE_RESET", "GPU/Vulkan/DX", "Sterownik GPU zostal zresetowany w trakcie renderowania."},
	0x887a000a: {"DXGI_ERROR_WAS_STILL_DRAWING", "GPU/Vulkan/DX", "GPU bylo zajete poprzednia klatka — sprawdz VSync/overlay/sterownik."},
	0x887a0020: {"DXGI_ERROR_DRIVER_INTERNAL_ERROR", "GPU/Vulkan/DX", "Wewnetrzny blad sterownika graficznego — sprawdz logi jadra (journalctl -k -b)."},
	0x887a0022: {"DXGI_ERROR_NOT_CURRENTLY_AVAILABLE", "GPU/Vulkan/DX", "Zasob DXGI chwilowo niedostepny (np. konflikt pelnego ekranu / Wayland)."},
	0x887a002d: {"DXGI_ERROR_SDK_COMPONENT_MISSING", "DLL/Runtime", "Brak komponentu SDK DirectX/DXGI w prefiksie Proton."},
}

// Nazwane kody NTSTATUS
var namedNTSTATUS = map[uint32][3]string{
	0xc0000001: {"STATUS_UNSUCCESSFUL", "Proton/Wine", "Ogolny blad jadra/API Wine podczas wywolania systemowego."},
	0xc0000005: {"STATUS_ACCESS_VIOLATION", "Silnik gry", "Naruszenie ochrony pamieci (crash gry, mod, prefiks Proton albo uszkodzone pliki)."},
	0xc0000008: {"STATUS_INVALID_HANDLE", "Proton/Wine", "Nieprawidlowy uchwyt systemowy w Wine/Proton."},
	0xc000000d: {"STATUS_INVALID_PARAMETER", "Proton/Wine", "Przekazano nieprawidlowy parametr do funkcji systemowej."},
	0xc0000017: {"STATUS_NO_MEMORY", "Linux Core", "Brak pamieci — sprawdz RAM/ZRAM oraz vm.max_map_count."},
	0xc0000018: {"STATUS_CONFLICTING_ADDRESSES", "Proton/Wine", "Konflikt adresow pamieci wirtualnej (czesto nakladka/mod/DLL lub duze gry 32-bit)."},
	0xc000001d: {"STATUS_ILLEGAL_INSTRUCTION", "Silnik gry", "Nieobslugiwana instrukcja CPU (np. gra wymaga AVX2/SSE4.2)."},
	0xc0000022: {"STATUS_ACCESS_DENIED", "Dysk/Uprawnienia", "Odmowa dostepu — sprawdz NTFS/exFAT, flagi noexec i wlasciciela plikow."},
	0xc0000034: {"STATUS_OBJECT_NAME_NOT_FOUND", "Steam", "Brak wymaganego pliku lub obiektu gry — zweryfikuj spojnosc plikow."},
	0xc0000043: {"STATUS_SHARING_VIOLATION", "Steam", "Plik jest aktualnie zablokowany przez inny proces."},
	0xc000007b: {"STATUS_INVALID_IMAGE_FORMAT", "DLL/Runtime", "Niezgodnosc 32/64-bit DLL (najczesciej uszkodzony MSVC++ Redist w prefiksie)."},
	0xc0000094: {"STATUS_INTEGER_DIVIDE_BY_ZERO", "Silnik gry", "Blad dzielenia przez zero wewnatrz gry lub sterownika."},
	0xc00000ba: {"STATUS_FILE_IS_A_DIRECTORY", "Steam", "Wskazana sciezka jest katalogiem zamiast plikiem wykonywalnym."},
	0xc00000fd: {"STATUS_STACK_OVERFLOW", "Silnik gry", "Przepelnienie stosu (rekurencja, blad moda lub silnika gry)."},
	0xc0000102: {"STATUS_FILE_CORRUPT_ERROR", "Steam", "Plik gry lub prefiksu jest uszkodzony — uruchom weryfikacje plikow."},
	0xc0000135: {"STATUS_DLL_NOT_FOUND", "DLL/Runtime", "Brak wymaganej biblioteki DLL — zweryfikuj pliki gry oraz Redist 228980."},
	0xc0000139: {"STATUS_ENTRYPOINT_NOT_FOUND", "DLL/Runtime", "Brak funkcji w bibliotece DLL (zla wersja DLL lub nieaktualny Proton/Redist)."},
	0xc000013a: {"STATUS_CONTROL_C_EXIT", "Proton/Wine", "Proces zakonczony przez przerwanie/sygnal zewnetrzny."},
	0xc0000142: {"STATUS_DLL_INIT_FAILED", "DLL/Runtime", "Nie powiodla sie inicjalizacja DLL (czesto uszkodzony prefiks Proton lub antycheat)."},
	0xc0000225: {"STATUS_NOT_FOUND", "Steam", "Nie znaleziono obiektu/biblioteki w prefiksie Proton."},
	0xc000026b: {"STATUS_DLL_INIT_FAILED_LOGOFF", "Proton/Wine", "Inicjalizacja DLL przerwana przy zamykaniu sesji Wine."},
	0xc0000374: {"STATUS_HEAP_CORRUPTION", "Silnik gry", "Uszkodzenie sterty pamieci (crash silnika, moda lub sterownika)."},
	0xc0000409: {"STATUS_STACK_BUFFER_OVERRUN", "Silnik gry", "Krytyczny blad bezpieczenstwa/pamieci w grze lub bibliotece C++."},
	0xc000040c: {"STATUS_ASSERT_FAILURE", "Silnik gry", "Wewnetrzna asercja krytyczna w silniku gry."},
	0xc0000417: {"STATUS_INVALID_CRUNTIME_PARAMETER", "DLL/Runtime", "Nieprawidlowy parametr przekazany do MSVC++ Runtime."},
	0xc000041d: {"STATUS_FATAL_USER_CALLBACK_EXCEPTION", "Proton/Wine", "Nieobsluzony wyjatek w wywolaniu zwrotnym UI/Wine."},
	0xc0000420: {"STATUS_ASSERTION_FAILURE", "Silnik gry", "Krytyczna asercja w kodzie gry — sprawdz spojnosc plikow."},
}

// Nazwane kody Vulkan VkResult
var namedVkResults = map[string][2]string{
	"VK_ERROR_OUT_OF_HOST_MEMORY":        {"GPU/Vulkan/DX", "Brak pamieci RAM dla sterownika Vulkan."},
	"VK_ERROR_OUT_OF_DEVICE_MEMORY":      {"GPU/Vulkan/DX", "Brak pamieci VRAM na karcie graficznej — obniz tekstury/rozdzielczosc."},
	"VK_ERROR_INITIALIZATION_FAILED":     {"GPU/Vulkan/DX", "Nie udalo sie uruchomic Vulkan — sprawdz sterowniki ICD i /dev/dri."},
	"VK_ERROR_DEVICE_LOST":               {"GPU/Vulkan/DX", "Utracono polaczenie z GPU (timeout piercienia AMDGPU / NVIDIA Xid / shader crash)."},
	"VK_ERROR_MEMORY_MAP_FAILED":         {"GPU/Vulkan/DX", "Blad mapowania pamieci Vulkan (sprawdz vm.max_map_count i VRAM)."},
	"VK_ERROR_LAYER_NOT_PRESENT":         {"GPU/Vulkan/DX", "Brak wymaganej warstwy Vulkan (np. MangoHud / Steam Overlay layer)."},
	"VK_ERROR_EXTENSION_NOT_PRESENT":     {"GPU/Vulkan/DX", "Sterownik GPU nie obsluguje wymaganego rozszerzenia Vulkan."},
	"VK_ERROR_FEATURE_NOT_PRESENT":       {"GPU/Vulkan/DX", "Brak wymaganej funkcji sprzetowej GPU (np. mesh shaders / ray tracing)."},
	"VK_ERROR_INCOMPATIBLE_DRIVER":       {"GPU/Vulkan/DX", "Niezgodna wersja sterownika Vulkan (zaktualizuj Mesa / NVIDIA)."},
	"VK_ERROR_TOO_MANY_OBJECTS":          {"GPU/Vulkan/DX", "Przekroczono limit obiektow Vulkan."},
	"VK_ERROR_FORMAT_NOT_SUPPORTED":      {"GPU/Vulkan/DX", "Format tekstury/bufora nie jest obslugiwany przez sterownik GPU."},
	"VK_ERROR_FRAGMENTED_POOL":           {"GPU/Vulkan/DX", "Fragmentacja puli deskryptorow Vulkan."},
	"VK_ERROR_SURFACE_LOST_KHR":          {"Audio/Wayland", "Utracono powierzchnie okna (Wayland/XWayland/zmiana monitora)."},
	"VK_ERROR_NATIVE_WINDOW_IN_USE_KHR":  {"Audio/Wayland", "Okno natywne jest juz zajete przez inny kontekst graficzny."},
	"VK_ERROR_OUT_OF_DATE_KHR":           {"Audio/Wayland", "Swapchain nieaktualny (zmiana rozdzielczosci/VRR/Wayland)."},
	"VK_ERROR_INCOMPATIBLE_DISPLAY_KHR":  {"Audio/Wayland", "Niezgodna konfiguracja wyswietlacza / HDR / Wayland."},
	"VK_ERROR_INVALID_SHADER_NV":         {"GPU/Vulkan/DX", "Blad kompilacji shadera — odswiez shadercache gry."},
	"VK_ERROR_FRAGMENTATION":             {"GPU/Vulkan/DX", "Fragmentacja pamieci Vulkan VRAM."},
	"VK_ERROR_INVALID_EXTERNAL_HANDLE":   {"GPU/Vulkan/DX", "Nieprawidlowy uchwyt wspoldzielony Vulkan/DRM/PRIME."},
	"VK_ERROR_FULL_SCREEN_EXCLUSIVE_MODE_LOST_EXT": {"Audio/Wayland", "Utracono wylaczny tryb pelnego ekranu (Alt-Tab / kompozytor Wayland)."},
}

// Sygnaly POSIX (exit codes 128 + signal)
var posixSignals = map[int][2]string{
	129: {"SIGHUP", "Proces zakonczony przez zamkniecie sesji/terminala."},
	130: {"SIGINT", "Proces przerwany przez uzytkownika (Ctrl+C)."},
	132: {"SIGILL", "Nielegalna instrukcja CPU (np. brak obslugi AVX/SSE4.2)."},
	133: {"SIGTRAP", "Pulapka debuggera / breakpoint w kodzie gry lub biblioteki."},
	134: {"SIGABRT", "Proces sam sie przerwal (abort/asercja/brak biblioteki)."},
	135: {"SIGBUS", "Blad magistrali / dostepu do mapowanego pliku (dysk/RAM)."},
	136: {"SIGFPE", "Blad arytmetyczny CPU (np. dzielenie przez zero)."},
	137: {"SIGKILL (OOM?)", "Proces zabity sygnalem SIGKILL — bardzo czesto brak RAM (OOM Killer)."},
	139: {"SIGSEGV", "Segmentation Fault — naruszenie ochrony pamieci (crash gry, sterownika lub moda)."},
	141: {"SIGPIPE", "Zerwany potok komunikacji (np. zamkniety proces potomny / Wine / Audio)."},
	143: {"SIGTERM", "Proces zostal zakonczony przez system lub uzytkownika."},
	159: {"SIGSYS", "Zablokowane wywolanie systemowe (filtr seccomp / sandbox kontenera)."},
}

// Kody Linux errno (dopasowywane wylacznie jako pelne slowa!)
var linuxErrno = map[string]string{
	"ENOSPC":       "Brak wolnego miejsca na dysku.",
	"EDQUOT":       "Przekroczono limit miejsca (quota) na dysku.",
	"EROFS":        "System plikow zamontowany tylko do odczytu (ro).",
	"EACCES":       "Brak uprawnien dostepu do pliku lub katalogu.",
	"EPERM":        "Operacja niedozwolona (brak uprawnien / bwrap / user namespaces).",
	"ENOENT":       "Nie znaleziono pliku lub katalogu (sprawdz case-sensitivity na ext4/btrfs).",
	"ENOTDIR":      "Jeden z elementow sciezki nie jest katalogiem.",
	"EISDIR":       "Sciezka wskazuje na katalog zamiast na plik.",
	"EMFILE":       "Przekroczono limit otwartych plikow procesu (esync -> podnies nofile!).",
	"ENFILE":       "Przekroczono systemowy limit otwartych plikow (fs.file-max).",
	"ENOMEM":       "Brak wolnej pamieci RAM / swap.",
	"EIO":          "Sprzetowy blad wejscia/wyjscia dysku (sprawdz SMART / kabel / dmesg).",
	"EXDEV":        "Proba przeniesienia pliku miedzy roznymi partycjami/dyskami.",
	"EBUSY":        "Plik lub zasob jest aktualnie uzywany przez inny proces.",
	"ETXTBSY":      "Plik wykonywalny jest aktualnie uruchomiony i nie mozna go nadpisac.",
	"ECONNREFUSED": "Polaczenie odrzucone (firewall / serwer niedostepny).",
	"ECONNRESET":   "Polaczenie zostalo zerwane przez zdalny serwer.",
	"ETIMEDOUT":    "Przekroczono limit czasu polaczenia sieciowego.",
	"EHOSTUNREACH": "Host docelowy nieosiagalny (sieci/VPN/DNS).",
	"ENETUNREACH":  "Brak trasy sieciowej do serwera.",
	"EADDRINUSE":   "Port sieciowy jest juz zajety przez inny proces.",
	"ENODEV":       "Brak urzadzenia sprzetowego (GPU/audio/kontroler).",
	"ENXIO":        "Nieprawidlowy adres lub urzadzenie I/O.",
	"EPIPE":        "Zerwany potok komunikacji miedzy procesami.",
	"ENOSYS":       "Nieobslugiwane wywolanie systemowe jadra (sprawdz wersje kernela).",
	"EINVAL":       "Nieprawidlowy argument wywolania systemowego.",
	"ECHILD":       "Proces potomny zakonczyl sie lub zniknal.",
}

var httpStatusHints = map[int]string{
	400: "Nieprawidlowe zadanie klienta HTTP (np. uszkodzony cache/manifest).",
	401: "Brak autoryzacji HTTP — zaloguj sie ponownie w Steam.",
	403: "Dostep zabroniony przez serwer/CDN (firewall, VPN lub blokada regionalna).",
	404: "Nie znaleziono zasobu na serwerze Steam/CDN (stary manifest?).",
	408: "Przekroczono czas oczekiwania na odpowiedz HTTP.",
	429: "Zbyt wiele zapytan (rate limit) — odczekaj kilka minut.",
	500: "Wewnetrzny blad serwera zdalnego.",
	502: "Blad bramy (Bad Gateway) — problem po stronie serwera/CDN.",
	503: "Serwis chwilowo niedostepny (np. konserwacja serwerow Steam).",
	504: "Przekroczono limit czasu bramy CDN (Gateway Timeout).",
}

var curatedRules = buildRules()

func buildRules() []Rule {
	mk := func(id, cat, sev, title, pat string, kw []string, cause, fixAction, fixLabel string, steps ...string) Rule {
		return Rule{
			ID: id, Category: cat, Severity: sev, Title: title,
			Keywords: kw,
			Pattern:  regexp.MustCompile("(?i)" + pat),
			Cause:    cause, FixSteps: steps, FixActionID: fixAction, FixLabel: fixLabel,
		}
	}
	return []Rule{
		// Steam & SteamStub (wylacznie oficjalna diagnostyka)
		mk("steam_load_error", "Steam", "BLAD", "Steam Application load error (0000065432)",
			`application load error\s+[a-z0-9]:\d{5,12}|0x0000ff96`,
			[]string{"application load error", "0x0000ff96"},
			"Blad komunikacji mechanizmu SteamStub/DRM gry z klientem Steam (zly lub konfliktujacy AppID, uszkodzone pliki gry, partycja NTFS/exFAT/noexec albo uszkodzony prefiks Proton).",
			"validate_game", "Zweryfikuj pliki gry",
			"Zatrzymaj inne uruchomione pozycje w Steam i sprawdz opcje uruchamiania.",
			"Uruchom oficjalna weryfikacje spojnosci plikow gry (steam://validate/<ID>).",
			"Upewnij sie, ze biblioteka jest na ext4/btrfs bez flagi noexec.",
			"Przy zamknietym Steam zresetuj compatdata/<ID> (kopia .bak) i przetestuj inna oficjalna wersje Protona.",
			"Uwaga: kscheck nie obchodzi DRM ani nie konfiguruje AppID 480 (Spacewar)."),
		mk("steam_missing_exe", "Steam", "BLAD", "Missing game executable (brak pliku wykonywalnego)",
			`missing game executable|missing executable`,
			[]string{"missing game executable", "missing executable"},
			"Brak pobranego depotu Windows (nie wymuszono Protona), wstrzymana aktualizacja, roznica wielkosci liter na ext4/btrfs albo przeniesiony folder gry.",
			"validate_game", "Zweryfikuj pliki gry",
			"Wymus Proton (Wlasciwosci -> Zgodnosc -> Proton Experimental / 9.0 / CachyOS).",
			"Uruchom diagnostyke sciezki .exe (wykrywa case-sensitivity i puste katalogi).",
			"Sprawdz spojnosc plikow gry w Steam lub odswiez appinfo.vdf (cache) przy zamknietym Steam."),
		mk("steam_content_locked", "Steam", "BLAD", "Content file locked (plik zablokowany)",
			`content file locked|failed to lock file`,
			[]string{"content file locked", "failed to lock file"},
			"Wiszacy proces gry, Wine lub Steam blokuje nadpisanie pliku podczas aktualizacji.",
			"stop_hung", "Zakoncz wiszace procesy",
			"Zamknij gre oraz zakoncz wiszace procesy Proton/Wine (SIGTERM).",
			"Calkowicie zamknij i uruchom ponownie Steam, potem wznow aktualizacje."),
		mk("steam_disk_write", "Dysk/Uprawnienia", "BLAD", "Disk write error (blad zapisu na dysku)",
			`disk write error|failed to write|write error.*steamapps`,
			[]string{"disk write error", "failed to write", "write error"},
			"Brak miejsca, partycja zamontowana 'ro', pliki utworzone jako root lub blad sprzetowy dysku.",
			"clean_cache", "Odswiez cache Steam",
			"Sprawdz wolne miejsce (>= 10 GB) i uprawnienia w zakladce 'Przeglad'.",
			"Sprawdz bledy jadra (journalctl -k -b) w zakladce 'Linux Core'."),
		mk("steam_corrupt_update", "Steam", "BLAD", "Corrupt update files / Corrupt disk",
			`corrupt update files|corrupt disk|corrupt content files`,
			[]string{"corrupt update files", "corrupt disk", "corrupt content files"},
			"Uszkodzone pliki w katalogu pobierania lub uszkodzenie danych w bibliotece Steam.",
			"clean_cache", "Odswiez cache Steam",
			"Sprawdz spojnosc plikow gry w Steam.",
			"Odswiez pamiec podreczna Steam (htmlcache / httpcache / appinfo.vdf -> .bak)."),
		mk("steam_no_licenses", "Steam", "UWAGA", "No licenses / brak uprawnien do AppID",
			`no licenses|no subscription`,
			[]string{"no licenses", "no subscription"},
			"Zalogowane konto Steam nie ma aktywnej licencji na dany AppID lub sesja/cache klienta wymaga odswiezenia.",
			"clean_cache", "Odswiez cache Steam",
			"Sprawdz, czy jestes zalogowany na wlasciwe konto Steam (lub Rodzine Steam).",
			"Zrestartuj Steam i odswiez pamiec podreczna klienta."),
		mk("steam_app_running", "Steam", "UWAGA", "App already running (gra juz uruchomiona)",
			`app already running|application already running`,
			[]string{"already running"},
			"Poprzedni proces gry lub wineserver nadal dziala w tle.",
			"stop_hung", "Zakoncz wiszace procesy",
			"Zakoncz wiszace procesy Proton/Wine i poczekaj kilka sekund przed kolejnym uruchomieniem."),
		mk("steam_api_init", "Steam", "BLAD", "SteamAPI_Init failed / Steam must be running",
			`steamapi_init.*fail|steam must be running|steam client is not running`,
			[]string{"steamapi_init", "steam must be running", "steam client is not running"},
			"Gra zostala uruchomiona bez kontekstu Steam (np. bezposrednio z pliku .exe lub z blednym steam_appid.txt).",
			"validate_game", "Zweryfikuj pliki gry",
			"Uruchamiaj gre bezposrednio przyciskiem GRAJ w kliencie Steam.",
			"Zweryfikuj pliki gry, aby przywrocic oryginalny steam_api64.dll."),
		mk("steam_cloud_sync", "Steam", "UWAGA", "Steam Cloud sync conflict / failed",
			`cloud sync.*(?:fail|conflict|unable)|unable to sync.*steam cloud`,
			[]string{"cloud sync", "steam cloud"},
			"Konflikt zapisow w chmurze Steam albo chwilowy problem z siecia.",
			"", "",
			"Uruchom test sieci w zakladce 'Testy na zywo' i porownaj daty zapisow przed nadpisaniem."),

		// Proton / Wine / pressure-vessel / bwrap
		mk("proton_bwrap_userns", "Linux Core", "BLAD", "pressure-vessel / bwrap: brak user namespaces",
			`bwrap:.*namespace|unprivileged_userns_clone|creating new namespace failed`,
			[]string{"bwrap:", "unprivileged_userns_clone", "creating new namespace failed"},
			"Jadro blokuje nieuprzywilejowane przestrzenie nazw uzytkownika wymagane przez Steam Linux Runtime (pressure-vessel).",
			"priv:userns_clone", "Wlacz userns (Polkit)",
			"Wlacz kernel.unprivileged_userns_clone=1 przez Linux Core / Polkit."),
		mk("proton_esync_files", "Linux Core", "BLAD", "Proton esync: za niski limit otwartych plikow (EMFILE)",
			`esync:.*too many open files|too many open files`,
			[]string{"too many open files"},
			"Limit deskryptorow plikow nofile jest zbyt niski dla mechanizmu synchronizacji esync.",
			"priv:nofile_limit", "Podnies nofile (Polkit)",
			"Podnies limit nofile do >= 1048576 w /etc/security/limits.d/ i przeloguj sie."),
		mk("proton_fsync_fallback", "Proton/Wine", "INFO", "Proton fsync niedostepny (fallback do esync/wineserver)",
			`fsync:.*(?:not supported|failed|disabled)`,
			[]string{"fsync:"},
			"Jadro nie udostepnia futex2/fsync lub zasob /dev/shm jest ograniczony.",
			"", "",
			"Na CachyOS fsync powinien dzialac domyslnie — sprawdz wersje jadra i Protona."),
		mk("proton_ntfs_prefix", "Dysk/Uprawnienia", "BLAD", "Prefiks Wine/Proton na NTFS/exFAT (bledy znakow / uprawnien)",
			`wine:.*(?:ntfs|exfat|dosdevices)|invalid filename.*compatdata`,
			[]string{"wine:", "compatdata"},
			"Partycje Windows nie wspieraja symlinks i uprawnien POSIX wymaganych przez compatdata.",
			"", "",
			"Przenies katalog compatdata lub cala biblioteke Steam na partycje ext4 lub btrfs."),
		mk("proton_out_of_memory", "Linux Core", "BLAD", "Out of memory / VirtualAlloc failed / vm.max_map_count",
			`out of memory|virtualalloc failed|failed to allocate|cannot allocate memory|oom-killer|killed process`,
			[]string{"out of memory", "virtualalloc failed", "failed to allocate", "cannot allocate memory", "oom-killer", "killed process"},
			"Zabraklo RAM/VRAM lub zbyt niski parametr vm.max_map_count (nowoczesne gry DX12 / Unreal Engine).",
			"priv:vm_max_map_count", "Ustaw max_map_count (Polkit)",
			"Ustaw vm.max_map_count=2147483642 przez Linux Core / Polkit.",
			"Zamknij ciezkie aplikacje w tle (przegladarki) i sprawdz aktywnosc ZRAM."),
		mk("proton_runtime_corrupt", "Proton/Wine", "BLAD", "Blad Steam Linux Runtime (scout / soldier / sniper / 4.0)",
			`(?:steamlinuxruntime|pressure-vessel)[^\n]{0,48}(?:error|fail|corrupt|missing|cannot|denied|crash)|missing runtime`,
			[]string{"steamlinuxruntime", "pressure-vessel", "missing runtime"},
			"Uszkodzone lub niepelne srodowisko kontenerowe Steam Linux Runtime.",
			"repair_runtimes", "Zweryfikuj Runtime (Steam)",
			"Uruchom oficjalna weryfikacje pakietow Steam Linux Runtime (1070560, 1391110, 1628350, 4183110) oraz Redist (228980)."),
		mk("proton_wineserver_mismatch", "Proton/Wine", "BLAD", "Niezgodna wersja wineserver / uszkodzony prefiks",
			`wineserver.*version mismatch|wrong version|wine: cannot find|failed to create prefix`,
			[]string{"version mismatch", "wrong version", "wine: cannot find", "failed to create prefix"},
			"Prefiks compatdata byl uzywany z inna wersja Protona/Wine lub zostal uszkodzony.",
			"reset_prefix", "Reset prefiksu (.bak)",
			"Zamknij Steam i przenies compatdata/<ID> do kopii zapasowej (.bak_<data>)."),
		mk("proton_bad_exe_format", "Proton/Wine", "BLAD", "Bad EXE format / Exec format error",
			`bad exe format|exec format error|not a valid win32`,
			[]string{"bad exe format", "exec format error", "not a valid win32"},
			"Nieprawidlowy plik wykonywalny, niezgodna architektura lub brak Protona dla gry Windows.",
			"validate_game", "Zweryfikuj pliki gry",
			"Wymus oficjalny Proton w Wlasciwosci -> Zgodnosc i sprawdz spojnosc plikow gry."),
		mk("proton_seh_pagefault", "Proton/Wine", "BLAD", "Wine unhandled page fault / SEH crash",
			`unhandled page fault|err:seh:|page fault on (?:read|write) access`,
			[]string{"page fault", "err:seh:"},
			"Crash pamieci wewnatrz gry dzialajacej pod Proton/Wine (bledny mod, niestabilny OC, bug danej wersji Proton).",
			"reset_prefix", "Reset prefiksu (.bak)",
			"Przetestuj inna wersje Protona (Experimental / 9.0 / proton-cachyos).",
			"Sprawdz integralnosc plikow gry oraz usun problematyczne mody."),

		// GPU / Vulkan / OpenGL / DXVK / VKD3D
		mk("gpu_amdgpu_reset", "GPU/Vulkan/DX", "BLAD", "AMDGPU ring gfx timeout / GPU reset",
			`amdgpu.*(?:ring gfx.*timeout|gpu reset|job timed out)|radv.*device lost`,
			[]string{"amdgpu", "radv"},
			"Sterownik AMD zresetowal karte (zbyt wysokie taktowanie/undervolt, shader crash albo bug sterownika Mesa).",
			"clean_shaders", "Odswiez shadercache",
			"Odswiez cache shaderow gry (przy zamknietym Steam) i przetestuj bez podkrecania.",
			"Zaktualizuj Mesa / jadro lub sprawdz journalctl -k -b."),
		mk("gpu_nvidia_xid", "GPU/Vulkan/DX", "BLAD", "NVIDIA Xid kernel GPU error",
			`nvrm:\s*xid\s*\(`,
			[]string{"nvrm:"},
			"Sprzetowy lub sterownikowy blad GPU NVIDIA (Xid — czesto VRAM, zasilanie, OC albo sterownik).",
			"clean_shaders", "Odswiez shadercache",
			"Sprawdz kod Xid w journalctl -k -b, zaktualizuj sterownik NVIDIA i wyczysc cache shaderow."),
		mk("gpu_intel_hang", "GPU/Vulkan/DX", "BLAD", "Intel GPU (i915/xe) hang / reset",
			`(?:i915|xe).*gpu hang|anv.*device lost`,
			[]string{"gpu hang", "anv"},
			"Sterownik graficzny Intel wykryl zawieszenie GPU.",
			"clean_shaders", "Odswiez shadercache",
			"Zaktualizuj Mesa/kernel oraz odswiez cache shaderow."),
		mk("gpu_dx12_unsupported", "GPU/Vulkan/DX", "BLAD", "DirectX 12 / Shader Model 6 not supported",
			`directx 12 is not supported|dx12 is not supported|shader model 6`,
			[]string{"is not supported", "shader model 6"},
			"VKD3D-Proton nie uruchomil sie poprawnie (brak Vulkan 1.3+, brakujacy sterownik ICD albo stara karta GPU).",
			"priv:install_vulkan", "Zainstaluj Vulkan (Polkit)",
			"Zaktualizuj sterowniki Vulkan/Mesa i sprawdz wynik testu Vulkan w zakladce 'Testy na zywo'.",
			"Jesli gra ma tryb DX11, przetestuj opcje uruchamiania: -dx11."),
		mk("gpu_no_vulkan", "GPU/Vulkan/DX", "BLAD", "Brak sterownika Vulkan / ICD loader",
			`no vulkan driver|vulkan.*failed to initialize|vkcreateinstance failed|failed to create vulkan instance`,
			[]string{"vulkan", "vkcreateinstance"},
			"Brak zainstalowanych bibliotek Vulkan (szczegolnie 32-bit lib32-vulkan-icd-loader dla starszych gier).",
			"priv:install_vulkan", "Zainstaluj Vulkan (Polkit)",
			"Zainstaluj pakiety Vulkan 64-bit i 32-bit przez panel Linux Core / Polkit."),
		mk("gpu_opengl_context", "GPU/Vulkan/DX", "BLAD", "Blad inicjalizacji OpenGL / GLX / EGL",
			`failed to create gl context|glx.*error|egl.*fail|no matching fbconfig|libgl error`,
			[]string{"gl context", "glx", "egl", "fbconfig", "libgl error"},
			"Brak bibliotek OpenGL/lib32-mesa, zly sterownik ICD lub brak dostepu rw do /dev/dri/renderD*.",
			"priv:gpu_groups", "Sprawdz grupy GPU (Polkit)",
			"Sprawdz test OpenGL oraz dostep /dev/dri w zakladce 'Testy na zywo'."),
		mk("gpu_shader_corrupt", "GPU/Vulkan/DX", "UWAGA", "Blad kompilacji / pamieci shaderow",
			`shader[^\n]{0,36}(?:corrupt|compile fail|cache error|failed)|pipeline creation failed|fossilize[^\n]{0,36}(?:fail|error|corrupt)`,
			[]string{"shader", "pipeline creation failed", "fossilize"},
			"Uszkodzona pamiec podreczna shaderow po aktualizacji gry lub sterownika GPU.",
			"clean_shaders", "Odswiez shadercache",
			"Zamknij Steam i odswiez cache shaderow (.bak_<data>)."),
		mk("gpu_out_of_vram", "GPU/Vulkan/DX", "BLAD", "Out of video memory (brak pamieci VRAM)",
			`out of video memory|video memory.*exhausted|trying to allocate a rendering resource`,
			[]string{"video memory", "rendering resource"},
			"Karta graficzna wyczerpala dostepna pamiec VRAM (zbyt wysokie tekstury/rozdzielczosc lub wyciek pamieci).",
			"clean_shaders", "Odswiez shadercache",
			"Obniz jakosc tekstur/cieni/rozdzielczosc i zamknij aplikacje uzywajace GPU w tle."),
		mk("gpu_gamescope_fail", "Audio/Wayland", "UWAGA", "Blad gamescope / HDR / WSI",
			`gamescope.*(?:error|fail)|vk_hdr_metadata|failed to acquire.*swapchain`,
			[]string{"gamescope", "vk_hdr_metadata", "swapchain"},
			"Konflikt parametrow gamescope, VRR lub HDR na obecnej sesji Wayland/X11.",
			"", "",
			"Przetestuj uruchomienie bez gamescope lub bez flagi PROTON_ENABLE_HDR=1."),

		// Runtime DLL / .so / .NET / Mono / kodeki (wymagaja kontekstu bledu lub samej nazwy DLL)
		mk("dll_vcredist", "DLL/Runtime", "BLAD", "Brak bibliotek Microsoft Visual C++ (VCRUNTIME/MSVCP)",
			`^(?:vcruntime|msvcp|msvcr|vcomp|mfc)\d{2,3}(?:_\d)?\.dll$|(?:import_dll|cannot open|not found|missing|failed to load|could not load|err:module)[^\n]{0,52}(?:(?:vcruntime|msvcp|msvcr|vcomp|mfc)\d{2,3}(?:_\d)?\.dll|api-ms-win-crt-)`,
			[]string{"vcruntime", "msvcp", "msvcr", "vcomp", "mfc", "api-ms-win-crt-"},
			"Brakujacy lub uszkodzony pakiet MSVC++ Redistributable wewnatrz prefiksu Proton.",
			"validate_228980", "Zweryfikuj Redist 228980",
			"Zweryfikuj oficjalny Steamworks Common Redistributables (AppID 228980).",
			"Jesli problem nie ustepuje, zresetuj compatdata/<ID> (kopia .bak) przy zamknietym Steam."),
		mk("dll_directx_legacy", "DLL/Runtime", "BLAD", "Brak starszych bibliotek DirectX (d3dx9/xinput/xaudio)",
			`^(?:d3dx(?:9|10|11)_\d+|d3dcompiler_\d+|xinput\d_\d|xaudio\d_\d)\.dll$|(?:import_dll|cannot open|not found|missing|failed to load|could not load|err:module)[^\n]{0,52}(?:d3dx(?:9|10|11)_\d+|d3dcompiler_\d+|xinput\d_\d|xaudio\d_\d)\.dll`,
			[]string{"d3dx", "d3dcompiler_", "xinput", "xaudio"},
			"Gra wymaga komponentow DirectX June 2010 / XAudio2 / XInput w prefiksie Proton.",
			"validate_228980", "Zweryfikuj Redist 228980",
			"Zweryfikuj AppID 228980 (Steamworks Redistributables) i odtworz prefiks Proton."),
		mk("dll_dotnet_mono", "DLL/Runtime", "BLAD", "Blad .NET / Wine Mono / mscoree.dll",
			`^mscoree\.dll$|(?:not found|missing|failed|error|cannot)[^\n]{0,48}(?:mscoree\.dll|wine-mono|dotnet)|clr error|system\.runtime\.interopservices`,
			[]string{"mscoree.dll", "wine-mono", "dotnet", "clr error", "interopservices"},
			"Brak lub niezgodnosc srodowiska .NET / Wine Mono wewnatrz prefiksu Proton.",
			"validate_228980", "Zweryfikuj Redist 228980",
			"Zweryfikuj AppID 228980 oraz przetestuj nowsza wersje Protona (Experimental / CachyOS)."),
		mk("dll_media_foundation", "Proton/Wine", "UWAGA", "Brak kodeka wideo / Media Foundation (czarny ekran w przerywnikach)",
			`(?:err:|not found|missing|failed|cannot|stub)[^\n]{0,40}(?:mfplat|quartz|wmvcore)\.dll|media foundation[^\n]{0,30}(?:error|fail|missing)|gstreamer[^\n]{0,30}missing`,
			[]string{"mfplat.dll", "quartz.dll", "wmvcore.dll", "media foundation", "gstreamer"},
			"Brak kodekow wideo lub wtyczek GStreamer w Protonie/systemie (typowe przy filmikach intro).",
			"", "",
			"Przetestuj nowszy Proton Experimental / proton-cachyos / GE-Proton z pelnymi kodekami."),
		mk("dll_glibc_mismatch", "DLL/Runtime", "BLAD", "Niezgodnosc wersji GLIBC / libstdc++.so.6",
			`glibc_\d+\.\d+.*not found|cxxabi_\d+\.\d+.*not found|glibcxx_\d+\.\d+.*not found`,
			[]string{"glibc_", "cxxabi_", "glibcxx_"},
			"Gra natywna zostala uruchomiona bez kontenera Steam Linux Runtime lub z przestarzalymi bibliotekami systemowymi.",
			"repair_runtimes", "Zweryfikuj Runtime (Steam)",
			"W Steam -> Wlasciwosci -> Zgodnosc wymus Steam Linux Runtime (sniper/soldier)."),

		// Anti-Cheat & Launchers
		mk("ac_eac", "Anti-Cheat", "UWAGA", "Easy Anti-Cheat (EAC) — blad uruchomienia / brak runtime",
			`easy\s*anti-?cheat[^\n]{0,40}(?:error|fail|not installed|missing|blocked|cannot)|eac\s+(?:error|failed|not installed)`,
			[]string{"anti-cheat", "anticheat", "eac"},
			"Czesc gier z EAC wymaga pakietu Proton EasyAntiCheat Runtime lub nie ma wlaczonej obslugi Linux przez tworcow.",
			"validate_game", "Zweryfikuj pliki gry",
			"Sprawdz w Steam narzedzie 'Proton EasyAntiCheat Runtime' oraz status kompatybilnosci gry (ProtonDB)."),
		mk("ac_battleye", "Anti-Cheat", "UWAGA", "BattlEye — blad uruchomienia / brak runtime",
			`battleye.*(?:error|fail|blocked|not running)`,
			[]string{"battleye"},
			"Gra wymaga Proton BattlEye Runtime lub nie wspiera Linuksa na serwerach wieloosobowych.",
			"validate_game", "Zweryfikuj pliki gry",
			"Upewnij sie, ze zainstalowane jest narzedzie 'Proton BattlEye Runtime' w bibliotece Narzedzia Steam."),

		// Silniki gier
		mk("engine_unreal_fatal", "Silnik gry", "BLAD", "Unreal Engine LowLevelFatalError / Fatal error",
			`lowlevelfatalerror|ue\d?-.*fatal|the ue\d?-\S+ game has crashed`,
			[]string{"lowlevelfatalerror", "fatal", "game has crashed"},
			"Krytyczny blad silnika Unreal Engine (czesto DX12/shader/VRAM, mod lub niestabilna wersja Proton).",
			"clean_shaders", "Odswiez shadercache",
			"Sprobuj opcji uruchamiania -dx11, wyczysc shadercache i przetestuj Proton Experimental / CachyOS."),
		mk("engine_unity_crash", "Silnik gry", "BLAD", "Unity / UnityPlayer / Mono crash",
			`(?:unityplayer\.dll|monobleedingedge)[^\n]{0,48}(?:crash|error|fail|not found|exception)|failed to initialize graphics`,
			[]string{"unityplayer.dll", "monobleedingedge", "initialize graphics"},
			"Blad silnika Unity podczas inicjalizacji grafiki lub ladowania bibliotek.",
			"validate_game", "Zweryfikuj pliki gry",
			"Uruchom weryfikacje plikow gry oraz przetestuj -force-vulkan lub -force-d3d11."),
		mk("engine_java_jvm", "Silnik gry", "BLAD", "Blad JVM / Java (OutOfMemory / LWJGL)",
			`java\.lang\.outofmemoryerror|exception in thread|lwjgl.*fail|hs_err_pid`,
			[]string{"outofmemoryerror", "exception in thread", "lwjgl", "hs_err_pid"},
			"Crash maszyny wirtualnej Java lub biblioteki graficznej LWJGL.",
			"", "",
			"Zweryfikuj ilosc przydzielonego RAM oraz poprawnosc sterownika OpenGL/Vulkan."),

		// Wayland / Audio / Network / TLS / Kernel
		mk("sess_wayland_display", "Audio/Wayland", "BLAD", "Brak polaczenia z serwerem wyswietlania (Wayland/X11)",
			`could not connect to display|wayland connection|cannot open display|failed to open x display|sdl.*no available video device`,
			[]string{"display", "wayland connection", "video device"},
			"Brak zmiennej DISPLAY/WAYLAND_DISPLAY, XDG_RUNTIME_DIR lub nieaktywny XWayland.",
			"", "",
			"Sprawdz w zakladce 'Linux Core' status XWayland oraz XDG_RUNTIME_DIR.",
			"Nie uruchamiaj gier/Steam przez sudo (traca dostep do gniazda Wayland/X11)."),
		mk("sess_audio_fail", "Audio/Wayland", "UWAGA", "Blad serwera dzwieku (PipeWire / PulseAudio / ALSA / FAudio)",
			`pipewire.*error|pulseaudio.*fail|alsa lib.*(?:error|cannot)|openal.*fail|no audio device|faudio.*(?:error|fail)`,
			[]string{"pipewire", "pulseaudio", "alsa lib", "openal", "audio device", "faudio"},
			"Niedostepne gniazdo dzwieku lub brak 32-bitowych bibliotek audio (lib32-libpulse / lib32-pipewire).",
			"", "",
			"Sprawdz status Audio (PipeWire/PulseAudio) w zakladce 'Testy na zywo'."),
		mk("net_tls_cert", "Siec/TLS", "BLAD", "Blad certyfikatu TLS / SSL (zly zegar systemowy?)",
			`x509:.*certificate|ssl_error|certificate verify failed|sec_e_cert_expired`,
			[]string{"x509:", "ssl_error", "certificate verify failed", "sec_e_cert_expired"},
			"Nieprawidlowa data/godzina systemowa albo przestarzaly pakiet ca-certificates.",
			"", "",
			"Wlacz synchronizacje czasu: timedatectl set-ntp true.",
			"Sprawdz test 'Zegar systemowy i TLS' w zakladce 'Testy na zywo'."),
		mk("net_steam_offline", "Siec/TLS", "UWAGA", "Brak lacznosci z serwerami Steam / timeout",
			`no internet connection|failed to reach steam|connection timed out|could not resolve host`,
			[]string{"no internet connection", "failed to reach steam", "connection timed out", "could not resolve host"},
			"Problem z internetem, DNS, firewallem lub konserwacja serwerow Steam.",
			"", "",
			"Uruchom test 'Lacznosc z serwerami Steam' w zakladce 'Testy na zywo'."),
		mk("fs_split_lock", "Linux Core", "UWAGA", "split_lock detected (mozliwe przyciecia gry)",
			`split_lock.*detect|split lock`,
			[]string{"split_lock", "split lock"},
			"Jadro wlacza spowolnienie przy nieporownanych operacjach atomowych — czeste w starszych grach pod Protonem.",
			"priv:split_lock", "Wylacz split_lock (Polkit)",
			"W zakladce 'Auto-Naprawa' mozesz opcjonalnie ustawic kernel.split_lock_mitigate=0."),
	}
}

func GetStats() types.ErrDBStats {
	return types.ErrDBStats{
		CuratedRules:      len(curatedRules),
		SteamEResults:     len(steamEResults),
		NamedHRESULT:      len(namedHRESULT),
		NamedNTSTATUS:     len(namedNTSTATUS),
		NamedVkResults:    len(namedVkResults),
		NamedLinuxErrno:   len(linuxErrno),
		NamedPOSIXSignals: len(posixSignals),
		DecoderFamilies:   9, // SteamLoad, HRESULT/DXGI/D3D, NTSTATUS, VkResult, EResult, POSIX signals, Linux errno, HTTP 4xx/5xx, dynamic DLL/.so
		NumericCodeSpace:  "HRESULT/DXGI/D3D/NTSTATUS (32-bit hex) + EResult (1–127) + POSIX (129–159) + errno + HTTP (4xx/5xx) + DLL/.so",
	}
}

func shouldDecodeGenericHex(clean string, code uint32) bool {
	if (code & 0x80000000) == 0 {
		return false
	}
	if reFaultAddrCtx.MatchString(clean) && !strings.Contains(strings.ToLower(clean), "hresult") && !strings.Contains(strings.ToLower(clean), "ntstatus") {
		return false
	}
	// Typowe prefiksy bledow systemowych Windows / DXGI / D3D / NTSTATUS
	hi := code & 0xffff0000
	if hi == 0x80000000 || hi == 0x80040000 || hi == 0x80070000 || hi == 0x80090000 ||
		hi == 0x80130000 || hi == 0x88760000 || hi == 0x887a0000 || hi == 0x88990000 ||
		hi == 0xc0000000 || hi == 0xc0040000 || hi == 0xc0150000 || hi == 0xd0000000 {
		return true
	}
	return reHexContext.MatchString(clean)
}

// AnalyzeLine dopasowuje pojedyncza linie / wklejony blad do regul i dekoderow dynamicznych.
func AnalyzeLine(text, source string) []types.ErrMatch {
	clean := strings.TrimSpace(text)
	if len(clean) < 3 {
		return nil
	}
	low := strings.ToLower(clean)

	var out []types.ErrMatch
	var seen map[string]bool
	appid := ""
	snip := ""
	metaReady := false

	push := func(m types.ErrMatch) {
		if !metaReady {
			appid = extractAppID(clean, source)
			snip = sanitizeSnippet(clean)
			seen = make(map[string]bool, 4)
			metaReady = true
		}
		if m.AppID == "" {
			m.AppID = appid
		}
		key := m.RuleID + "|" + m.AppID
		if seen[key] {
			return
		}
		seen[key] = true
		if m.Count == 0 {
			m.Count = 1
		}
		if m.Source == "" {
			m.Source = source
		}
		if m.Snippet == "" {
			m.Snippet = snip
		}
		out = append(out, m)
	}

	// 1. Reguly kuratorowane (szybki prefiltr keyword -> regexp tylko przy trafieniu!)
	for _, r := range curatedRules {
		hit := len(r.Keywords) == 0
		for _, kw := range r.Keywords {
			if strings.Contains(low, kw) {
				hit = true
				break
			}
		}
		if !hit || !r.Pattern.MatchString(clean) {
			continue
		}
		title := r.Title
		if r.ID == "steam_load_error" {
			if sm := reSteamLoadErr.FindStringSubmatch(clean); len(sm) == 2 {
				title = "Steam Application load error " + strings.ToUpper(sm[1])
			}
		}
		push(types.ErrMatch{
			RuleID: r.ID, Category: r.Category, Severity: r.Severity,
			Title: title, Cause: r.Cause, FixSteps: r.FixSteps,
			FixActionID: r.FixActionID, FixLabel: r.FixLabel,
		})
	}

	// 2. Dekoder Vulkan VkResult (tylko gdy wystepuje 'vk_error_')
	if strings.Contains(low, "vk_error_") {
		upper := strings.ToUpper(clean)
		for vk, info := range namedVkResults {
			if strings.Contains(upper, vk) {
				push(types.ErrMatch{
					RuleID: "vk_" + strings.ToLower(vk), Category: info[0], Severity: "BLAD",
					Title: vk, Cause: info[1],
					FixSteps: []string{
						"Sprawdz test Vulkan w zakladce 'Testy na zywo' i logi jadra (journalctl -k -b).",
						"Przy powtarzajacych sie bledach odswiez shadercache i zaktualizuj Mesa/NVIDIA.",
					},
					FixActionID: "clean_shaders", FixLabel: "Odswiez shadercache",
				})
			}
		}
	}

	// 3. Dekoder hex: HRESULT / DXGI / Direct3D / NTSTATUS (tylko gdy wystepuje '0x')
	if strings.Contains(low, "0x") {
		for _, hm := range reHexCode.FindAllStringSubmatch(clean, 4) {
			hexStr := strings.ToLower(hm[1])
			val64, err := strconv.ParseUint(strings.TrimPrefix(hexStr, "0x"), 16, 32)
			if err != nil {
				continue
			}
			code := uint32(val64)
			if info, ok := namedHRESULT[code]; ok {
				fixID, fixLbl := "validate_game", "Zweryfikuj pliki gry"
				if code == 0x8007007e || code == 0x80040154 || code == 0x887a002d {
					fixID, fixLbl = "validate_228980", "Zweryfikuj Redist 228980"
				} else if code == 0x887a0005 || code == 0x887a0006 || code == 0x887a0007 || code == 0x88760868 {
					fixID, fixLbl = "clean_shaders", "Odswiez shadercache"
				} else if code == 0x8007000e {
					fixID, fixLbl = "priv:vm_max_map_count", "Ustaw max_map_count (Polkit)"
				}
				push(types.ErrMatch{
					RuleID: "hr_" + hexStr, Category: info[1], Severity: "BLAD",
					Title: fmt.Sprintf("%s (%s)", info[0], hexStr), Cause: info[2],
					FixSteps: []string{
						"Uruchom oficjalna weryfikacje plikow gry oraz test Vulkan.",
						"Przetestuj inna wersje Protona i sprawdz log PROTON_LOG=1.",
					},
					FixActionID: fixID, FixLabel: fixLbl,
				})
				continue
			}
			if info, ok := namedNTSTATUS[code]; ok {
				fixID, fixLbl := "validate_game", "Zweryfikuj pliki gry"
				if code == 0xc000007b || code == 0xc0000135 || code == 0xc0000139 || code == 0xc0000417 {
					fixID, fixLbl = "validate_228980", "Zweryfikuj Redist 228980"
				} else if code == 0xc0000017 {
					fixID, fixLbl = "priv:vm_max_map_count", "Ustaw max_map_count (Polkit)"
				} else if code == 0xc0000043 {
					fixID, fixLbl = "stop_hung", "Zakoncz wiszace procesy"
				}
				push(types.ErrMatch{
					RuleID: "nt_" + hexStr, Category: info[1], Severity: "BLAD",
					Title: fmt.Sprintf("%s (%s)", info[0], hexStr), Cause: info[2],
					FixSteps: []string{
						"Sprawdz integralnosc plikow gry i zaktualizuj sterowniki/Proton.",
						"Zbierz pelny log przez PROTON_LOG=1 %command%.",
					},
					FixActionID: fixID, FixLabel: fixLbl,
				})
				continue
			}
			if shouldDecodeGenericHex(clean, code) {
				sev := "HRESULT blad"
				fac := (code >> 16) & 0x1fff
				sub := code & 0xffff
				cat := "Proton/Wine"
				facName := fmt.Sprintf("0x%x", fac)
				switch fac {
				case 0x7:
					facName = "Win32"
				case 0x87a:
					facName = "DXGI"
					cat = "GPU/Vulkan/DX"
				case 0x876:
					facName = "Direct3D"
					cat = "GPU/Vulkan/DX"
				case 0x899:
					facName = "Direct2D"
					cat = "GPU/Vulkan/DX"
				case 0x4:
					facName = "COM/ITF"
				case 0x9:
					facName = "SSPI/TLS"
					cat = "Siec/TLS"
				case 0x13:
					facName = ".NET CLR"
					cat = "DLL/Runtime"
				case 0x15:
					facName = "SideBySide/SxS"
					cat = "DLL/Runtime"
				case 0x0:
					if (code & 0xf0000000) == 0xc0000000 {
						sev = "NTSTATUS blad"
						facName = "Kernel/Native"
					}
				}
				push(types.ErrMatch{
					RuleID: "hex_" + hexStr, Category: cat, Severity: "BLAD",
					Title: fmt.Sprintf("%s %s (facility %s, kod 0x%04x / %d)", sev, hexStr, facName, sub, sub),
					Cause: "Zdekodowany 32-bitowy kod systemowy Windows/DirectX/COM z logu lub komunikatu bledu.",
					FixSteps: []string{
						"Zweryfikuj pliki gry oraz Steamworks Redist (228980).",
						"Przetestuj inna wersje Protona i sprawdz pelny log PROTON_LOG=1.",
					},
					FixActionID: "validate_game", FixLabel: "Zweryfikuj pliki gry",
				})
			}
		}
	}

	// 4. Dekoder Steam EResult
	if strings.Contains(low, "result") {
		if m := reEResult.FindStringSubmatch(clean); len(m) == 2 {
			if code, err := strconv.Atoi(m[1]); err == nil && code > 1 {
				if info, ok := steamEResults[code]; ok {
					sev := "UWAGA"
					fixID, fixLbl := "", ""
					if code == 38 || code == 50 || code == 53 || code == 54 || code == 55 || code == 105 || code == 107 || code == 15 || code == 45 {
						sev = "BLAD"
					}
					if code == 9 || code == 45 || code == 56 {
						fixID, fixLbl = "validate_game", "Zweryfikuj pliki gry"
					} else if code == 32 {
						fixID, fixLbl = "stop_hung", "Zakoncz wiszace procesy"
					}
					push(types.ErrMatch{
						RuleID: fmt.Sprintf("eresult_%d", code), Category: "Steam", Severity: sev,
						Title: fmt.Sprintf("Steam EResult %d (%s)", code, info[0]), Cause: info[1],
						FixSteps:    []string{"Zrestartuj Steam lub sprawdz polaczenie i wolne miejsce na dysku."},
						FixActionID: fixID, FixLabel: fixLbl,
					})
				}
			}
		}
	}

	// 5. Dekoder sygnalow POSIX (exit 129..159)
	if strings.Contains(low, "exit") || strings.Contains(low, "signal") || strings.Contains(low, "status") || strings.Contains(low, "code") {
		if m := reExitSignal.FindStringSubmatch(clean); len(m) == 2 {
			if code, err := strconv.Atoi(m[1]); err == nil {
				if info, ok := posixSignals[code]; ok {
					sev := "BLAD"
					if code == 130 || code == 143 || code == 129 {
						sev = "UWAGA"
					}
					push(types.ErrMatch{
						RuleID: fmt.Sprintf("sig_%d", code), Category: "Linux Core", Severity: sev,
						Title: fmt.Sprintf("Zakonczenie sygnalem %s (exit %d)", info[0], code), Cause: info[1],
						FixSteps: []string{"Sprawdz logi jadra (journalctl -k -b) oraz RAM/VRAM."},
					})
				}
			}
		}
	}

	// 6. Dekoder Linux errno (pelne slowa, tylko wielkie litery E...)
	if strings.IndexByte(clean, 'E') >= 0 {
		for _, em := range reErrnoWord.FindAllStringSubmatch(clean, 4) {
			eno := em[1]
			desc, ok := linuxErrno[eno]
			if !ok {
				continue
			}
			fixID, fixLbl := "", ""
			switch eno {
			case "EMFILE":
				fixID, fixLbl = "priv:nofile_limit", "Podnies nofile (Polkit)"
			case "ENOMEM":
				fixID, fixLbl = "priv:vm_max_map_count", "Ustaw max_map_count (Polkit)"
			case "EPERM":
				fixID, fixLbl = "priv:userns_clone", "Sprawdz userns (Polkit)"
			case "EBUSY", "ETXTBSY":
				fixID, fixLbl = "stop_hung", "Zakoncz wiszace procesy"
			}
			push(types.ErrMatch{
				RuleID: "errno_" + strings.ToLower(eno), Category: "Linux Core", Severity: "BLAD",
				Title: "Blad systemowy Linux: " + eno, Cause: desc,
				FixSteps:    []string{"Sprawdz zakladke 'Linux Core' oraz uprawnienia i miejsce na dysku."},
				FixActionID: fixID, FixLabel: fixLbl,
			})
		}
	}

	// 7. Dekoder statusow HTTP (4xx/5xx)
	if strings.Contains(low, "http") {
		if m := reHTTPStatus.FindStringSubmatch(clean); len(m) == 2 {
			if code, err := strconv.Atoi(m[1]); err == nil {
				if desc, ok := httpStatusHints[code]; ok {
					push(types.ErrMatch{
						RuleID: fmt.Sprintf("http_%d", code), Category: "Siec/TLS", Severity: "UWAGA",
						Title: fmt.Sprintf("Blad HTTP %d", code), Cause: desc,
						FixSteps: []string{"Uruchom test 'Lacznosc z serwerami Steam' w zakladce 'Testy na zywo'."},
					})
				}
			}
		}
	}

	// 8. Dynamiczny dekoder brakujacych DLL i .so
	if strings.Contains(low, ".dll") {
		if m := reMissingDLL.FindStringSubmatch(clean); len(m) == 2 {
			dll := m[1]
			push(types.ErrMatch{
				RuleID: "dll_" + strings.ToLower(dll), Category: "DLL/Runtime", Severity: "BLAD",
				Title: "Brakujaca biblioteka DLL: " + dll,
				Cause: "Gra nie mogla zaladowac pliku DLL wewnatrz prefiksu Proton.",
				FixSteps: []string{
					"Zweryfikuj Steamworks Common Redistributables (AppID 228980) oraz pliki gry.",
					"W razie potrzeby zresetuj prefiks compatdata/<ID> (kopia .bak).",
				},
				FixActionID: "validate_228980", FixLabel: "Zweryfikuj Redist 228980",
			})
		}
	}
	if strings.Contains(low, ".so") {
		if m := reMissingSO.FindStringSubmatch(clean); len(m) == 2 {
			so := m[1]
			push(types.ErrMatch{
				RuleID: "so_" + strings.ToLower(so), Category: "DLL/Runtime", Severity: "BLAD",
				Title: "Brakujaca biblioteka Linux: " + so,
				Cause: "Brak wymaganej biblioteki dzielonej .so w systemie lub kontenerze Steam Linux Runtime.",
				FixSteps: []string{
					"Wymus Steam Linux Runtime (sniper/soldier) w Steam -> Wlasciwosci -> Zgodnosc.",
					"Zainstaluj brakujacy pakiet systemowy (np. 32-bitowa wersje lib32-* na CachyOS/Arch).",
				},
				FixActionID: "repair_runtimes", FixLabel: "Zweryfikuj Runtime (Steam)",
			})
		}
	}

	return out
}

// AnalyzeText analizuje wieloliniowy wklejony komunikat/fragment logu i deduplikuje wyniki.
func AnalyzeText(text, source string) []types.ErrMatch {
	agg := map[string]*types.ErrMatch{}
	var order []string
	lines := strings.Split(text, "\n")
	if len(lines) > 2000 {
		lines = lines[len(lines)-2000:]
	}
	for _, ln := range lines {
		for _, m := range AnalyzeLine(ln, source) {
			key := m.RuleID + "|" + m.AppID
			if existing, ok := agg[key]; ok {
				existing.Count++
			} else {
				cp := m
				agg[key] = &cp
				order = append(order, key)
			}
		}
	}
	out := make([]types.ErrMatch, 0, len(order))
	for _, k := range order {
		out = append(out, *agg[k])
	}
	return out
}

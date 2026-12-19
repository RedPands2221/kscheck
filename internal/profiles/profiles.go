package profiles

import (
	"fmt"
	"strings"

	"github.com/RedPands2221/kscheck/internal/types"
)

func Build(rep *types.AuditReport) []types.CompatProfile {
	e := rep.Env
	c := e.Core

	hasAMD, hasNVIDIA, hasIntel, hasRadeonLegacy := false, false, false, false
	var maxVRAM uint64
	for _, g := range c.GPUs {
		switch g.Vendor {
		case "AMD":
			hasAMD = true
			if g.Driver == "radeon" {
				hasRadeonLegacy = true
			}
		case "NVIDIA":
			hasNVIDIA = true
		case "Intel":
			hasIntel = true
		}
		if g.VRAMBytes > maxVRAM {
			maxVRAM = g.VRAMBytes
		}
	}
	multiGPU := len(c.GPUs) > 1
	lowVRAM := maxVRAM > 0 && maxVRAM <= 6*1024*1024*1024 // <= 6 GiB
	vramGB := float64(maxVRAM) / (1024 * 1024 * 1024)
	highThreads := c.CPUThreads >= 12
	isWayland := e.SessionType == "wayland"
	hasGamePerf := e.Tools["game-performance"]
	hasGamemode := e.Tools["gamemoderun"]
	hasGamescope := e.Tools["gamescope"]
	hasMangohud := e.Tools["mangohud"]

	list := make([]types.CompatProfile, 0, 22)

	// --- STARSZE GPU ---
	recWineD3D := hasRadeonLegacy || len(e.VulkanICDs) == 0
	reasonWineD3D := ""
	if hasRadeonLegacy {
		reasonWineD3D = "Wykryto starszy sterownik jadra 'radeon' (bez natywnego Vulkan)."
	} else if len(e.VulkanICDs) == 0 {
		reasonWineD3D = "Brak wykrytych plikow Vulkan ICD."
	}
	list = append(list, types.CompatProfile{
		ID: "gpu_wined3d", Category: "Starsze GPU",
		Title:        "Fallback OpenGL (WineD3D) zamiast Vulkan",
		WhenToUse:    "Dla starszych kart GPU bez Vulkan 1.3 (GCN 1/2, starsze GTX/Intel HD) lub gdy gra wywala sie przy starcie DXVK/VKD3D.",
		LaunchOption: "PROTON_USE_WINED3D=1 %command%",
		Caveat:       "Znacznie wolniejsze od DXVK/VKD3D — stosuj jako ostatnia deske ratunku dla starszych gier i kart.",
		Recommended:  recWineD3D, Reason: reasonWineD3D, Copyable: true,
	})

	list = append(list, types.CompatProfile{
		ID: "gpu_dx11_fallback", Category: "Starsze GPU",
		Title:        "Wymus DirectX 11 (-dx11) zamiast DirectX 12",
		WhenToUse:    "Gdy nowa gra DX12 (szczegolnie Unreal Engine 4/5) daje blad DX12 unsupported, DEVICE_LOST lub ma niskie FPS na starszej karcie.",
		LaunchOption: "%command% -dx11",
		Caveat:       "Dziala tylko w grach posiadajacych tryb DX11 (np. UE4/UE5, czesc gier AAA).",
		Recommended:  lowVRAM, Reason: func() string {
			if lowVRAM {
				return fmt.Sprintf("Wykryto <= 6 GB VRAM (%.1f GB) — DX11 bywa stabilniejszy i lzejszy od DX12.", vramGB)
			}
			return ""
		}(), Copyable: true,
	})

	list = append(list, types.CompatProfile{
		ID: "gpu_vkd3d_no_hvv", Category: "Starsze GPU",
		Title:        "VKD3D-Proton: wylacz Host-Visible VRAM (no_upload_hvv)",
		WhenToUse:    "Usuwa spadki FPS, przyciecia i problemy z pamiecia DX12 przy Resizable BAR / SAM lub na kartach z mala pamiecia VRAM (np. RX 570 / GTX 1060 / 1650).",
		LaunchOption: "VKD3D_CONFIG=no_upload_hvv %command%",
		Caveat:       "W czesci nowszych gier z duza pamiecia VRAM nie zmienia wydajnosci — bezpieczne do testu.",
		Recommended:  lowVRAM || hasAMD, Reason: func() string {
			if lowVRAM {
				return fmt.Sprintf("Przydatne dla wykrytej pamieci VRAM (%.1f GB).", vramGB)
			}
			if hasAMD {
				return "Bezpieczne obejscie do testu przy problemach z DX12 / SAM na kartach AMD."
			}
			return ""
		}(), Copyable: true,
	})

	list = append(list, types.CompatProfile{
		ID: "gpu_vkd3d_fl12_0", Category: "Starsze GPU",
		Title:        "VKD3D-Proton: ogranicz Feature Level do 12_0",
		WhenToUse:    "Gdy starsza karta DX12 (Polaris / Maxwell / Pascal) zglasza brak funkcji Feature Level 12_1/12_2.",
		LaunchOption: "VKD3D_FEATURE_LEVEL=12_0 %command%",
		Caveat:       "Nowsze tytuly wymagajace Mesh Shaders / 12_2 nadal moga sie nie uruchomic.",
		Recommended:  lowVRAM, Reason: func() string {
			if lowVRAM {
				return "Przydatne przy starszych kartach 4–6 GB VRAM w grach DX12."
			}
			return ""
		}(), Copyable: true,
	})

	if hasRadeonLegacy || hasAMD {
		list = append(list, types.CompatProfile{
			ID: "gpu_amd_si_cik", Category: "Starsze GPU",
			Title:       "Starsze AMD GCN 1.0/2.0: przelacz sterownik z 'radeon' na 'amdgpu'",
			WhenToUse:   "Dla kart HD 7000 / R7 / R9 (Southern/Sea Islands), aby wlaczyc wsparcie Vulkan (RADV) i DXVK.",
			KernelHint:  "radeon.si_support=0 amdgpu.si_support=1 radeon.cik_support=0 amdgpu.cik_support=1",
			Caveat:      "Parametr jadra (bootloader GRUB / systemd-boot) — nie opcja Steam. Wymaga pelnego wsparcia w kernelu.",
			Recommended: hasRadeonLegacy,
			Reason:      func() string { if hasRadeonLegacy { return "Aktywny modul 'radeon' — amdgpu daje Vulkan/RADV." }; return "" }(),
			Copyable:    true,
		})
	}

	// --- NOWSZE GPU ---
	list = append(list, types.CompatProfile{
		ID: "gpu_nvidia_rtx", Category: "Nowsze GPU",
		Title:        "NVIDIA RTX: wlacz NVAPI (DLSS / Reflex) + Ray Tracing DX12",
		WhenToUse:    "Dla kart NVIDIA RTX 2000/3000/4000/5000, aby odblokowac DLSS, Reflex oraz DXR w nowszych grach DX12.",
		LaunchOption: "PROTON_ENABLE_NVAPI=1 VKD3D_CONFIG=dxr,dxr11 %command%",
		Caveat:       "W najnowszym Protonie NVAPI bywa wlaczone domyslnie, ale jawna flaga pomaga starszym wersjom.",
		Recommended:  hasNVIDIA && !lowVRAM,
		Reason:       func() string { if hasNVIDIA { return "Wykryto karte graficzna NVIDIA." }; return "" }(),
		Copyable:     true,
	})

	list = append(list, types.CompatProfile{
		ID: "gpu_vkd3d_dxr", Category: "Nowsze GPU",
		Title:        "Ray Tracing DX12 (DXR) w VKD3D-Proton",
		WhenToUse:    "Dla nowszych kart AMD RDNA 2/3/4, NVIDIA RTX oraz Intel Arc obslugujacych sprzetowy ray tracing.",
		LaunchOption: "VKD3D_CONFIG=dxr,dxr11 %command%",
		Caveat:       "Wymaga nowoczesnego sterownika Mesa (RADV/ANV) lub NVIDIA oraz GPU ze sprzetowa obsluga RT (RX 6000+/RTX/Arc).",
		Recommended:  false,
		Reason:       "", Copyable: true,
	})

	if hasNVIDIA {
		list = append(list, types.CompatProfile{
			ID: "gpu_nvidia_cache", Category: "Nowsze GPU",
			Title:        "NVIDIA: trwaly cache shaderow (mniej przyciec)",
			WhenToUse:    "Zapobiega usuwaniu skompilowanych shaderow po przekroczeniu domyslnego limitu na kartach NVIDIA.",
			LaunchOption: "__GL_SHADER_DISK_CACHE=1 __GL_SHADER_DISK_CACHE_SKIP_CLEANUP=1 %command%",
			Caveat:       "Zwieksza nieco zajete miejsce przez cache shaderow na dysku.",
			Recommended:  true, Reason: "Wykryto GPU NVIDIA.", Copyable: true,
		})
	}

	// --- MULTI-GPU / LAPTOPY ---
	list = append(list, types.CompatProfile{
		ID: "mgpu_prime_nvidia", Category: "Multi-GPU",
		Title:        "Laptop NVIDIA Optimus: wymus dedykowane GPU (dGPU)",
		WhenToUse:    "Gdy gra na laptopie uruchamia sie na slabej karcie zintegrowanej (Intel/AMD) zamiast na karcie NVIDIA.",
		LaunchOption: "__NV_PRIME_RENDER_OFFLOAD=1 __GLX_VENDOR_LIBRARY_NAME=nvidia __VK_LAYER_NV_optimus=NVIDIA_only %command%",
		Caveat:       "Jesli masz zainstalowany skrypt 'prime-run', mozesz uzyc krotszego: prime-run %command%.",
		Recommended:  multiGPU && hasNVIDIA,
		Reason:       func() string { if multiGPU && hasNVIDIA { return "Wykryto wiele kart GPU (w tym NVIDIA)." }; return "" }(),
		Copyable:     true,
	})
	list = append(list, types.CompatProfile{
		ID: "mgpu_dri_prime", Category: "Multi-GPU",
		Title:        "Laptop AMD / Intel: wymus dedykowane GPU (DRI_PRIME=1)",
		WhenToUse:    "Dla laptopow z dwoma kartami graficznymi (iGPU + dGPU AMD/Intel), gdy gra wybiera wolniejszy uklad.",
		LaunchOption: "DRI_PRIME=1 %command%",
		Caveat:       "Na niektorych konfiguracjach karta dedykowana ma indeks 2 (DRI_PRIME=2).",
		Recommended:  multiGPU && !hasNVIDIA && (hasAMD || hasIntel),
		Reason:       func() string { if multiGPU && !hasNVIDIA { return "Wykryto wiele kart GPU (Mesa/DRM)." }; return "" }(),
		Copyable:     true,
	})

	// --- CPU & SCHEDULER ---
	var missingISA []string
	if !c.HasSSE42 {
		missingISA = append(missingISA, "SSE4.2")
	}
	if !c.HasAVX {
		missingISA = append(missingISA, "AVX")
	}
	if !c.HasAVX2 {
		missingISA = append(missingISA, "AVX2")
	}
	isaSummary := fmt.Sprintf("SSE4.2=%v · AVX=%v · AVX2=%v · AVX-512=%v", c.HasSSE42, c.HasAVX, c.HasAVX2, c.HasAVX512)
	if len(missingISA) > 0 {
		list = append(list, types.CompatProfile{
			ID: "cpu_isa_warn", Category: "CPU",
			Title:       "Starsze CPU: brak instrukcji " + strings.Join(missingISA, ", "),
			WhenToUse:   "Diagnostyka bledow SIGILL (exit 132) i STATUS_ILLEGAL_INSTRUCTION (0xc000001d) w nowych grach.",
			KernelHint:  isaSummary,
			Caveat:      "Brakujacych instrukcji sprzetowych CPU nie da sie w pelni naprawic opcja uruchamiania; niektore gry oferuja starsze gałęzie (beta) lub patche spolecznosci.",
			Recommended: true, Reason: "Wykryto brak instrukcji w /proc/cpuinfo.", Copyable: false,
		})
	} else {
		list = append(list, types.CompatProfile{
			ID: "cpu_isa_ok", Category: "CPU",
			Title:       "Zestawy instrukcji CPU OK (" + strings.TrimSpace(c.CPUModel) + ")",
			WhenToUse:   "Informacja o wspieranych instrukcjach CPU dla nowoczesnych gier.",
			KernelHint:  isaSummary,
			Caveat:      "Procesor spelnia wymagania SSE4.2 / AVX / AVX2 wspolczesnych gier.",
			Recommended: false, Copyable: false,
		})
	}

	list = append(list, types.CompatProfile{
		ID: "cpu_topology_4", Category: "CPU",
		Title:        "Obejście starych gier pod nowe CPU (WINE_CPU_TOPOLOGY=4)",
		WhenToUse:    "Gdy starsza gra 32-bit/DX9 zawiesza sie, nie uruchamia albo tnie na procesorach z duza liczba watkow (12–32+, Intel P/E-cores, AMD multi-CCD).",
		LaunchOption: "WINE_CPU_TOPOLOGY=4:0,1,2,3 %command%",
		Caveat:       "Ogranicza gre do 4 watkow logicznych — nie stosuj w nowych grach AAA wymagajacych wielu rdzeni.",
		Recommended:  false,
		Reason:       func() string { if highThreads { return fmt.Sprintf("Twoje CPU ma %d watkow — uzyj tylko dla starszych gier.", c.CPUThreads) }; return "" }(),
		Copyable:     true,
	})

	list = append(list, types.CompatProfile{
		ID: "cpu_no_sync", Category: "CPU",
		Title:        "Obejście zawieszeń synchronizacji (wyłącz esync / fsync)",
		WhenToUse:    "Gdy gra zawiesza sie przy ladowaniu lub na starszym jadrze bez futex2 / z niskim limitem nofile.",
		LaunchOption: "PROTON_NO_ESYNC=1 PROTON_NO_FSYNC=1 %command%",
		Caveat:       "Moze lekko obnizyc wydajnosc CPU — uzywaj tylko jesli gra sie zacina lub sypie EMFILE.",
		Recommended:  !c.NofileUnlimited && c.NofileHard < 524288,
		Reason:       func() string { if !c.NofileUnlimited && c.NofileHard < 524288 { return "Niski limit nofile (zalecane podniesienie w Linux Core)." }; return "" }(),
		Copyable:     true,
	})

	if e.IsCachyOS {
		list = append(list, types.CompatProfile{
			ID: "cpu_ntsync", Category: "CPU",
			Title:        "CachyOS / nowoczesny kernel: wymus NTSYNC",
			WhenToUse:    "Nowoczesny sterownik synchronizacji jadra Linux (alternatywa dla esync/fsync z nizszym narzutem CPU).",
			LaunchOption: "PROTON_USE_NTSYNC=1 %command%",
			Caveat:       "Wymaga jadra i buildu Proton z obsluga /dev/ntsync (dostepne m.in. w CachyOS i nowszych kernelach).",
			Recommended:  true, Reason: "Wykryto CachyOS.", Copyable: true,
		})
	}

	if hasGamePerf {
		list = append(list, types.CompatProfile{
			ID: "cpu_game_perf", Category: "CPU",
			Title:        "CachyOS game-performance (governor wydajnosci)",
			WhenToUse:    "Przelacza zarzadce CPU na czas gry, aby zmniejszyc spadki 1% low FPS.",
			LaunchOption: "game-performance %command%",
			Recommended:  true, Reason: "Wykryto narzedzie game-performance.", Copyable: true,
		})
	} else if hasGamemode {
		list = append(list, types.CompatProfile{
			ID: "cpu_gamemode", Category: "CPU",
			Title:        "Feral GameMode (automatyczne strojenie CPU/I/O)",
			WhenToUse:    "Optymalizuje priorytet procesu, governor CPU oraz zarzadzanie energia w trakcie gry.",
			LaunchOption: "gamemoderun %command%",
			Recommended:  true, Reason: "Wykryto narzedzie gamemoderun.", Copyable: true,
		})
	}

	// --- WAYLAND / OBRAZ / FPS ---
	list = append(list, types.CompatProfile{
		ID: "wl_native", Category: "Wayland/Obraz",
		Title:        "Natywny sterownik Wayland (Wine-Wayland)",
		WhenToUse:    "Nizsze opoznienie wejscia oraz wsparcie HDR na sesjach KDE Plasma / Hyprland / GNOME Wayland (Proton-CachyOS / GE / nowszy Experimental).",
		LaunchOption: "PROTON_ENABLE_WAYLAND=1 %command%",
		Caveat:       "Tryb eksperymentalny — w czesci gier moze wylaczyc nakladke Steam Overlay.",
		Recommended:  isWayland,
		Reason:       func() string { if isWayland { return "Wykryto sesje Wayland (" + e.Desktop + ")." }; return "" }(),
		Copyable:     true,
	})

	list = append(list, types.CompatProfile{
		ID: "wl_gamescope_fsr", Category: "Wayland/Obraz",
		Title:        "Upscaling FSR (720p → 1080p) przez gamescope",
		WhenToUse:    "Dla starszych/slabszych GPU i laptopow — gra renderuje sie w 720p, a gamescope ostro skaluje obraz do 1080p (AMD FSR).",
		LaunchOption: "gamescope -w 1280 -h 720 -W 1920 -H 1080 -F fsr -f -- %command%",
		Caveat:       func() string {
			if !hasGamescope {
				return "Wymaga pakietu gamescope (np. sudo pacman -S gamescope)."
			}
			return "Mozesz zmienic -W / -H na rozdzielczosc swojego monitora."
		}(),
		Recommended:  hasGamescope && lowVRAM,
		Reason:       func() string { if hasGamescope && lowVRAM { return "Dobre dla slabszego GPU z <= 6 GB VRAM." }; return "" }(),
		Copyable:     true,
	})

	list = append(list, types.CompatProfile{
		ID: "gpu_fps_cap", Category: "Wayland/Obraz",
		Title:        "Limit 60 FPS (DXVK_FRAME_RATE=60)",
		WhenToUse:    "Stabilizuje temperatury na laptopach i starszych kartach oraz zapobiega skokom uzycia GPU w menu gry.",
		LaunchOption: "DXVK_FRAME_RATE=60 %command%",
		Caveat:       "Dotyczy gier DX9/10/11 przez DXVK (dla DX12 uzyj ograniczenia w grze lub MangoHud).",
		Recommended:  false, Copyable: true,
	})

	// --- DIAGNOSTYKA ---
	list = append(list, types.CompatProfile{
		ID: "diag_proton_log", Category: "Diagnostyka",
		Title:        "Pelny log diagnostyczny Proton (PROTON_LOG=1)",
		WhenToUse:    "Zapisuje plik ~/steam-<APPID>.log, ktory kscheck automatycznie przeskanuje po nieudanym uruchomieniu gry.",
		LaunchOption: "PROTON_LOG=1 %command%",
		Caveat:       "Po zdiagnozowaniu bledu usun flage, aby log nie zajmowal miejsca na dysku.",
		Recommended:  false, Copyable: true,
	})
	if hasMangohud {
		list = append(list, types.CompatProfile{
			ID: "diag_mangohud", Category: "Diagnostyka",
			Title:        "Nakladka FPS / GPU / CPU / VRAM (MangoHud)",
			WhenToUse:    "Pokazuje temperature, uzycie GPU/CPU/VRAM i wykres frametime w trakcie gry.",
			LaunchOption: "mangohud %command%",
			Recommended:  false, Copyable: true,
		})
	}

	return list
}

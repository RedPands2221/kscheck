package profiles

import (
	"testing"

	"github.com/RedPands2221/kscheck/internal/types"
)

func TestBuildHardwareProfiles(t *testing.T) {
	rep := &types.AuditReport{
		Env: types.EnvironmentInfo{
			IsCachyOS:   true,
			SessionType: "wayland",
			Desktop:     "Hyprland",
			VulkanICDs:  []string{"/usr/share/vulkan/icd.d/radeon_icd.x86_64.json"},
			Tools:       map[string]bool{"gamescope": true, "mangohud": true, "game-performance": true},
			Core: types.CoreInfo{
				CPUModel:        "AMD Test CPU",
				CPUThreads:      12,
				HasSSE42:        true,
				HasAVX:          true,
				HasAVX2:         false,
				NofileUnlimited: true,
				GPUs: []types.GPUDevice{
					{Card: "card0", Vendor: "AMD", Driver: "amdgpu", VRAMBytes: 4 * 1024 * 1024 * 1024},
				},
			},
		},
	}
	list := Build(rep)
	byID := map[string]types.CompatProfile{}
	for _, p := range list {
		byID[p.ID] = p
	}
	for _, must := range []string{"gpu_wined3d", "gpu_dx11_fallback", "gpu_vkd3d_no_hvv", "cpu_isa_warn", "cpu_topology_4", "cpu_ntsync", "wl_native", "wl_gamescope_fsr"} {
		if _, ok := byID[must]; !ok {
			t.Fatalf("missing profile %q", must)
		}
	}
	if !byID["cpu_isa_warn"].Recommended {
		t.Error("expected cpu_isa_warn to be recommended when AVX2 is missing")
	}
	if !byID["gpu_vkd3d_no_hvv"].Recommended {
		t.Error("expected gpu_vkd3d_no_hvv to be recommended for 4GB VRAM AMD GPU")
	}
	if !byID["wl_native"].Recommended {
		t.Error("expected wl_native to be recommended on Wayland")
	}
}

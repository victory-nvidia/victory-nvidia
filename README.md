# victory-nvidia

GeForce RTX-oriented build of the open-source **VIctory** compatibility layer (foxhound lineage), pairing NVIDIA Streamline DLSS Super Resolution and 2x–6x Frame Generation with NaN shader scrubbing and 8GB/12GB VRAM budget presets.

<table>
  <tr>
<img width="640" height="360" alt="images1" src="https://github.com/user-attachments/assets/b3e1c927-b207-4491-8fa6-f1cccda5d40d" />
<img width="640" height="360" alt="images2" src="https://github.com/user-attachments/assets/80816452-2c65-466e-8f4b-86537755e56f" />

  </tr>
</table>

> [!WARNING]
> Zero copyrighted game assets, console firmware, or NVIDIA SDK binaries are bundled. Point the runtime to your own legally obtained dumps and signed NVIDIA Streamline DLLs.

## Streamline SDK Preflight (`VICTORY_DLSS_DIR`)

Place signed `nvngx_dlss.dll` and `sl.interposer.dll` from the NVIDIA Streamline SDK (`lib/Windows_x86_64/rel`) into a local directory, export `VICTORY_DLSS_DIR`, and verify before launch:

```powershell
$env:VICTORY_DLSS_DIR = "C:\SDK\Streamline\lib\Windows_x86_64\rel"
go run ./cmd/rtx-preflight -config configs/victory_rtx.ini
```

<p align="center">
  <img width="743" height="413" alt="images3" src="https://github.com/user-attachments/assets/7c3c4939-9ef3-48a2-8574-fae1bfe73cb1" />
<img width="1920" height="1080" alt="images4" src="https://github.com/user-attachments/assets/28892cb5-be66-49ee-97fc-1c31e0c89e20" />

</p>

## In-Game Controls & RTX Safeguards

- **`F1` Settings Overlay** — Adjusts DLSS quality mode, 2x–6x Frame Generation multiplier, and internal 1440p render scale live.
- **`F3` Telemetry HUD** — Displays frametime graph, VRAM residency, and shader pre-warming status.
- **NaN Scrubbing** — Clamps invalid shader outputs that otherwise cause RTX water block artifacts and color banding.
- **8GB / 12GB+ VRAM Profiles** — Selects Series S or Series X memory budgets in `configs/victory_rtx.ini` (notes in `docs/streamline_setup.md`).

<p align="center">
 <img width="596" height="335" alt="images5" src="https://github.com/user-attachments/assets/922d4105-4cc8-4ec1-bb9c-0845e831fca0" />

</p>

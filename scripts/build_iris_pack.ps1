<#
.SYNOPSIS
    Builds the official Iris reference avatar pack (iris-official-1.0.0.aafpack)
    from a read-only local GeminiIris assets directory without mutating GeminiIris.
#>
param(
    [string]$SourceAssets = "D:\Development\GeminiIris\assets",
    [string]$TrayIcon     = "D:\Development\GeminiIris\src\pet\tray_icon.png",
    [string]$OutFile      = "D:\Development\AAF-phase2\dist\iris-official-1.0.0.aafpack"
)

$ErrorActionPreference = "Stop"

if (-not (Test-Path $SourceAssets)) {
    throw "Source assets directory not found: $SourceAssets"
}

$stageDir = Join-Path ([System.IO.Path]::GetTempPath()) ("aaf_iris_pack_" + [Guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $stageDir -Force | Out-Null

try {
    $utf8NoBom = New-Object System.Text.UTF8Encoding($false)

    # Copy media assets (read-only from GeminiIris)
    foreach ($sub in @("video", "anchors", "audio")) {
        $srcSub = Join-Path $SourceAssets $sub
        if (Test-Path $srcSub) {
            $dstSub = Join-Path $stageDir (Join-Path "assets" $sub)
            New-Item -ItemType Directory -Path $dstSub -Force | Out-Null
            Copy-Item -Path (Join-Path $srcSub "*") -Destination $dstSub -Force
        }
    }
    if (Test-Path $TrayIcon) {
        Copy-Item -Path $TrayIcon -Destination (Join-Path $stageDir "preview.png") -Force
    }

    $avatarToml = @'
schema_version = "1.0"

[meta]
id = "iris-official"
name = "Iris"
version = "1.0.0"
author = "WittyRyuji"
license = "MIT"
min_runtime = "0.2.0"

[meta.default_names]
self = "我"
user = "Ryuji"

[canvas]
width = 240
height = 430

[canvas.presets]
s = [190, 340]
m = [240, 430]
l = [300, 535]

[renderer]
type = "chroma_video"
chroma_color = "#00FF00"
similarity = 0.36
smoothness = 0.10
spill_suppress = 0.95

# Immutable 4-state backbone (idle / working / asking / error) + optional done
[states.idle]
loop = { src = "assets/video/green_idle_loop.mp4", speed = 1.0 }
fallback_image = "assets/anchors/P_Green_Idle.jpg"

[states.working]
enter_from_idle = { src = "assets/video/green_idle_to_working.mp4", speed = 1.45 }
loop = { src = "assets/video/green_working_baroque_loop.mp4", speed = 1.0 }
fallback_image = "assets/anchors/P_Green_Working_Baroque.jpg"

[states.asking]
enter_from_idle = { src = "assets/video/green_idle_to_asking.mp4", speed = 1.25 }
loop = { src = "assets/video/green_asking_loop.mp4", speed = 1.0 }
exit_to_idle = { src = "assets/video/green_asking_to_idle.mp4", speed = 1.25 }
fallback_image = "assets/anchors/P_Green_Asking.jpg"

[states.error]
enter_from_idle = { src = "assets/video/green_idle_to_error.mp4", speed = 1.25 }
loop = { src = "assets/video/green_error_loop.mp4", speed = 1.0 }
exit_to_idle = { src = "assets/video/green_error_to_idle.mp4", speed = 1.25 }
fallback_image = "assets/anchors/P_Green_Error.jpg"

[states.done]
once = { src = "assets/video/green_working_to_done_idle.mp4", speed = 1.2 }
settle_to = "idle"
fallback_image = "assets/anchors/P_Green_Idle.jpg"

# Optional autonomous desktop behaviors
[behaviors.stroll]
enabled = true
walk = { src = "assets/video/green_walk_side.mp4", speed = 1.45, loop_end_ms = 3585 }
stop = { src = "assets/video/green_walk_to_idle.mp4", speed = 1.65 }

[behaviors.peek]
enabled = true
side_moods = [
  { src = "assets/video/green_peek_curious.mp4", speed = 1.0 },
  { src = "assets/video/green_peek_impatient.mp4", speed = 1.0 },
  { src = "assets/video/green_peek_bored.mp4", speed = 1.0 }
]
window_top = { src = "assets/video/green_peek_window_top.mp4", speed = 1.0 }
bottom = { src = "assets/video/green_peek_bottom.mp4", speed = 1.0 }

# Optional L2D interactive hitboxes (normalized UV coordinates)
[interaction]
overpoke_threshold = 4
overpoke_window_sec = 60
overpoke_action = "peek_side"

[[hitboxes]]
id = "ears_flower"
shape = "rect"
uv = [0.24, 0.14, 0.76, 0.24]
clip = "assets/video/green_touch_ears.mp4"

[[hitboxes]]
id = "headpat"
shape = "rect"
uv = [0.30, 0.22, 0.70, 0.34]
clip = "assets/video/green_touch_headpat.mp4"

[[hitboxes]]
id = "chest"
shape = "rect"
uv = [0.34, 0.36, 0.66, 0.50]
clip = "assets/video/green_touch_chest.mp4"

[[hitboxes]]
id = "hands"
shape = "rect"
uv = [0.14, 0.44, 0.86, 0.60]
clip = "assets/video/green_touch_hands.mp4"

[[hitboxes]]
id = "tail"
shape = "rect"
uv = [0.60, 0.58, 0.88, 0.76]
clip = "assets/video/green_touch_tail.mp4"

[[hitboxes]]
id = "legs"
shape = "rect"
uv = [0.28, 0.64, 0.72, 0.90]
clip = "assets/video/green_touch_legs.mp4"

# Multi-agent fairy-glow presence styling
[multiagent]
style = "fairy_glow"
max_wisps = 8
breath_period_sec = [4.5, 6.5]
rim_light_strength = 0.14
trail_length = 10

[multiagent.colors]
working = "#8AE8FF"
done = "#8CF5CB"
asking = "#D8BAFF"
error = "#FF9CB2"
'@

    $dialoguesToml = @'
sub_probability = 0.10

[[states.done]]
text = "做好啦，%User%可以验收了。"
sub = "…alles erledigt."
audio = "assets/audio/zh_v2_done.wav"
sub_audio = "assets/audio/de_done.wav"

[[states.done]]
text = "这一轮已经全部整理好了，随时可看。"
sub = "…gar nicht so schwer."
audio = "assets/audio/zh_v2_done_2.wav"
sub_audio = "assets/audio/de_done.wav"

[[states.done]]
text = "收工，细节也都顺手核对过了。"
sub = "…sauber abgeschlossen."
audio = "assets/audio/zh_v2_done_3.wav"
sub_audio = "assets/audio/de_done.wav"

[[states.done]]
text = "搞定啦，来看看合不合心意？"
sub = "…hoffentlich gefällt es dir."
audio = "assets/audio/zh_v2_done_4.wav"
sub_audio = "assets/audio/de_done.wav"

[[states.done]]
text = "任务完成，%Self%没让你久等吧。"
sub = "…pünktlich wie immer."
audio = "assets/audio/zh_v2_done_5.wav"
sub_audio = "assets/audio/de_done.wav"

[[states.done]]
text = "结果已经放在台面上了，%User%过目一下。"
sub = "…bereit zur Prüfung."
audio = "assets/audio/zh_v2_done_6.wav"
sub_audio = "assets/audio/de_done.wav"

[[states.done]]
text = "这一步顺利落盘了，下一项随时叫%Self%。"
sub = "…was steht als Nächstes an?"
audio = "assets/audio/zh_v2_done_7.wav"
sub_audio = "assets/audio/de_done.wav"

[[states.asking]]
text = "%User%，这里需要你拍板一下。"
sub = "…wie möchtest du vorgehen?"
audio = "assets/audio/zh_v2_asking.wav"
sub_audio = "assets/audio/de_asking.wav"

[[states.asking]]
text = "有个关键分支，等%User%确认方向。"
sub = "…bitte kurz entscheiden."
audio = "assets/audio/zh_v2_asking_2.wav"
sub_audio = "assets/audio/de_asking.wav"

[[states.asking]]
text = "卡在一个待确认项，%User%看一下？"
sub = "…deine Entscheidung fehlt noch."
audio = "assets/audio/zh_v2_asking_3.wav"
sub_audio = "assets/audio/de_asking.wav"

[[states.asking]]
text = "先停在这里等你回复，%User%。"
sub = "…ich warte kurz auf dich."
audio = "assets/audio/zh_v2_asking_4.wav"
sub_audio = "assets/audio/de_asking.wav"

[[states.error]]
text = "出状况了，%Self%把现场留着给你看。"
sub = "…oh je, da stimmt etwas nicht."
audio = "assets/audio/zh_v2_error.wav"
sub_audio = "assets/audio/de_error.wav"

[[states.error]]
text = "这边报了个错，我们顺着根因查一下。"
sub = "…schauen wir uns das mal an."
audio = "assets/audio/zh_v2_error_2.wav"
sub_audio = "assets/audio/de_error.wav"

[[states.error]]
text = "执行被拦住了，%User%来瞧一眼日志。"
sub = "…kleiner Stolperstein."
audio = "assets/audio/zh_v2_error_3.wav"
sub_audio = "assets/audio/de_error.wav"

[[states.error]]
text = "不太对劲，这步没过去。"
sub = "…hmm, das ging schief."
audio = "assets/audio/zh_v2_error_4.wav"
sub_audio = "assets/audio/de_error.wav"

[[working_thoughts]]
text = "……"

[[working_thoughts]]
text = "hmm……"

[[working_thoughts]]
text = "好麻烦……算了，还是老老实实拆开看。"
sub = "…so umständlich."

[[working_thoughts]]
text = "这一段逻辑有点绕，容%Self%再理一遍。"
sub = "…Moment, kurz nachdenken."

[[working_thoughts]]
text = "先顺着调用链往下摸，应该快到根因了。"
sub = "…gleich hab ich's."

[[working_thoughts]]
text = "嗯……这里藏了个不起眼的边界条件。"
sub = "…aha, da versteckt sich was."

[[working_thoughts]]
text = "星盘转得挺顺，再给%Self%一点时间。"
sub = "…läuft ganz gut."

[[working_thoughts]]
text = "进度推进中，%User%可以先喝口水。"
sub = "…mach kurz Pause."

[[touch.ears_flower]]
text = "耳朵和发饰别突然碰，很让%Self%分心。"
sub = "…nicht einfach an die Ohren fassen."

[[touch.ears_flower]]
text = "这朵白鸢尾花弄歪了可不好看，%User%把手收回去。"
sub = "…pass auf die Iris auf."

[[touch.ears_flower]]
text = "……行了，就这一次，%User%别得寸进尺。"
sub = "…nur dieses eine Mal."

[[touch.headpat]]
text = "……别把%Self%当小孩子摸头啊，%User%。"
sub = "…ich bin kein Kind."

[[touch.headpat]]
text = "手法倒是挺轻的……咳，头发别给%Self%揉乱了。"
sub = "…eigentlich gar nicht so schlecht."

[[touch.headpat]]
text = "方案还没定稿就来摸头，想敷衍%Self%吗，%User%？"
sub = "…du Schlawiner."

[[touch.chest]]
text = "……%User%，你的光标放哪儿呢？给我移开。"
sub = "…was fällt dir ein?!"

[[touch.chest]]
text = "再点一下，今晚的代码评审%Self%可不会手软。"
sub = "…unverschämt."

[[touch.chest]]
text = "收敛一点，%User%！别把场面搞得这么难看。"
sub = "…reiß dich zusammen!"

[[touch.hands]]
text = "有需要讨论的设计%User%直接开口就行，不用拉袖子。"
sub = "…brauchst du meine Hilfe?"

[[touch.hands]]
text = "写久了记得活动一下手腕，%Self%可不想看你累垮。"
sub = "…mach kurz eine Pause."

[[touch.tail]]
text = "尾巴是禁区，%User%把手拿开。"
sub = "…Finger weg vom Schwanz."

[[touch.tail]]
text = "再碰%Self%的尾巴，接下来半小时你自己查日志。"
sub = "…hmph, gemein."

[[touch.legs]]
text = "视线抬高一点，%User%，代码在屏幕上不在%Self%腿环上。"
sub = "…guck auf den Bildschirm."

[[touch.legs]]
text = "别往奇怪的地方点，你的测试都跑绿了吗，%User%？"
sub = "…konzentrier dich."

[[touch.overpoked]]
text = "%User%……别老是戳%Self%玩啦！正经点，脸都被你弄烫了……%Self%先躲到边上冷静一下！"
sub = "…hör endlich auf, mir ist schon ganz heiß…"
'@

    [System.IO.File]::WriteAllText((Join-Path $stageDir "avatar.toml"), $avatarToml, $utf8NoBom)
    [System.IO.File]::WriteAllText((Join-Path $stageDir "dialogues.toml"), $dialoguesToml, $utf8NoBom)

    $outParent = Split-Path -Parent $OutFile
    if (-not (Test-Path $outParent)) {
        New-Item -ItemType Directory -Path $outParent -Force | Out-Null
    }
    if (Test-Path $OutFile) {
        Remove-Item $OutFile -Force
    }

    Add-Type -AssemblyName System.IO.Compression
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    $zip = [System.IO.Compression.ZipFile]::Open($OutFile, [System.IO.Compression.ZipArchiveMode]::Create)
    try {
        $files = Get-ChildItem -Path $stageDir -Recurse -File
        foreach ($f in $files) {
            $rel = $f.FullName.Substring($stageDir.Length + 1).Replace('\', '/')
            # Store already-compressed MP4/JPG/PNG without recompression overhead; deflate TOML/WAV.
            $ext = $f.Extension.ToLowerInvariant()
            $level = if ($ext -in @(".mp4", ".jpg", ".jpeg", ".png", ".webp")) {
                [System.IO.Compression.CompressionLevel]::NoCompression
            } else {
                [System.IO.Compression.CompressionLevel]::Optimal
            }
            [System.IO.Compression.ZipFileExtensions]::CreateEntryFromFile($zip, $f.FullName, $rel, $level) | Out-Null
        }
    } finally {
        $zip.Dispose()
    }

    $sizeMB = [Math]::Round((Get-Item $OutFile).Length / 1MB, 2)
    Write-Host "Built $OutFile ($sizeMB MB)"
} finally {
    if (Test-Path $stageDir) {
        Remove-Item $stageDir -Recurse -Force
    }
}

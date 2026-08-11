param(
    [Parameter(Mandatory = $true)]
    [string]$Path
)

$resolved = (Resolve-Path -LiteralPath $Path).Path
$bytes = [IO.File]::ReadAllBytes($resolved)
$recordSize = 140
$recordCount = 6500

if ($bytes.Length -ne ($recordCount * $recordSize + 4)) {
    throw "Unexpected ItemList.bin size $($bytes.Length); expected $($recordCount * $recordSize + 4)."
}

# The client checks EF_VOLATILE among the early effect slots to decide whether
# right-click sends MSG_UseItem. Match Entrada do Territorio exactly:
# EF_GRID=0, EF_VOLATILE=188, EF_NOTRADE=1, EF_NOTRADE=1.
foreach ($itemIndex in 4038..4042) {
    $offset = $itemIndex * $recordSize
    $effects = @(0x21, 0x00, 0x00, 0x00, 0x26, 0x00, 0xBC, 0x00, 0x7F, 0x00, 0x01, 0x00, 0x7F, 0x00, 0x01, 0x00)
    for ($i = 0; $i -lt $effects.Length; $i++) {
        $bytes[$offset + 80 + $i] = $effects[$i] -bxor 0x5A
    }
}

[IO.File]::WriteAllBytes($resolved, $bytes)

<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = [];
        for ($i = 0; $i < $size; $i++) {
            $blk = $i & 31;
            $input[$i] = $blk < 16 ? (65 + ($blk % 6)) : (65 + (($i * 7 + $blk) % 12));
        }

        return function ($count) use ($input) {
            $tIsMatch = [];
            $tA = [];
            $tB = [];
            $tLen = 0;

            $pos = 0;
            while ($pos < $count) {
                $start = $pos > 64 ? $pos - 64 : 0;
                $bestDist = 0;
                $bestLen = 0;
                $first = $input[$pos];
                for ($cur = $start; $cur < $pos; $cur++) {
                    if ($input[$cur] !== $first) {
                        continue;
                    }
                    $l = 1;
                    $maxL = $count - $pos;
                    if ($maxL > 18) {
                        $maxL = 18;
                    }
                    while ($l < $maxL && $input[$cur + $l] === $input[$pos + $l]) {
                        $l++;
                    }
                    if ($l > $bestLen) {
                        $bestLen = $l;
                        $bestDist = $pos - $cur;
                    }
                }
                if ($bestLen >= 3) {
                    $tIsMatch[$tLen] = 1;
                    $tA[$tLen] = $bestDist;
                    $tB[$tLen] = $bestLen;
                    $tLen++;
                    $pos += $bestLen;
                } else {
                    $tIsMatch[$tLen] = 0;
                    $tA[$tLen] = $first;
                    $tB[$tLen] = 0;
                    $tLen++;
                    $pos++;
                }
            }

            $out = [];
            $outLen = 0;
            for ($i = 0; $i < $tLen; $i++) {
                if ($tIsMatch[$i] === 0) {
                    $out[$outLen++] = $tA[$i];
                } else {
                    $dist = $tA[$i];
                    $ln = $tB[$i];
                    for ($k = 0; $k < $ln; $k++) {
                        $out[$outLen] = $out[$outLen - $dist];
                        $outLen++;
                    }
                }
            }

            $ck = 0;
            for ($i = 0; $i < $outLen; $i++) {
                $ck = ($ck * 31 + $out[$i]) % 1000003;
            }
            return ($tLen * 17 + $ck) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;

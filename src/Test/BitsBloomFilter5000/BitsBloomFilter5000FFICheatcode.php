<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        return function ($count) {
            $words = \array_fill(0, 256, 0);
            for ($i = 0; $i < $count; $i++) {
                $k = $i << 1;
                $u = $k & 0xFFFFFFFF;
                $p1 = (($k * 26543 + 17) ^ ($u >> 4)) & 16383;
                $p2 = (($k * 15973 + 97) ^ ($u >> 6)) & 16383;
                $p3 = (($k * 31337 + 53) ^ ($u >> 3)) & 16383;
                $words[$p1 >> 6] |= 1 << ($p1 & 63);
                $words[$p2 >> 6] |= 1 << ($p2 & 63);
                $words[$p3 >> 6] |= 1 << ($p3 & 63);
            }
            $hits = 0;
            $limit = $count << 1;
            for ($i = 0; $i < $limit; $i++) {
                $u = $i & 0xFFFFFFFF;
                $p1 = (($i * 26543 + 17) ^ ($u >> 4)) & 16383;
                if (($words[$p1 >> 6] & (1 << ($p1 & 63))) === 0) {
                    continue;
                }
                $p2 = (($i * 15973 + 97) ^ ($u >> 6)) & 16383;
                if (($words[$p2 >> 6] & (1 << ($p2 & 63))) === 0) {
                    continue;
                }
                $p3 = (($i * 31337 + 53) ^ ($u >> 3)) & 16383;
                if (($words[$p3 >> 6] & (1 << ($p3 & 63))) !== 0) {
                    $hits++;
                }
            }
            return (($hits << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;

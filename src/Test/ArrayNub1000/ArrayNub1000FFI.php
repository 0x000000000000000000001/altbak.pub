<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = [];
        for ($i = 0; $i < $size; $i++) {
            $input[] = ($i * 37 + 13) % 251;
        }
        $weightedChecksum = function ($values) {
            $total = 0;
            $index = 0;
            foreach ($values as $value) {
                $total += (1 + ($index % 2)) * $value;
                $index++;
            }
            return $total;
        };
        $nub = function ($xs) {
            $indexed = [];
            $len = \count($xs);
            for ($i = 0; $i < $len; $i++) {
                $indexed[] = [$i, $xs[$i]];
            }
            \usort($indexed, function ($a, $b) {
                $c = $a[1] <=> $b[1];
                return $c !== 0 ? $c : ($a[0] <=> $b[0]);
            });
            $dedup = [];
            for ($i = 0; $i < $len; $i++) {
                if ($i === 0 || $indexed[$i][1] !== $indexed[$i - 1][1]) {
                    $dedup[] = $indexed[$i];
                }
            }
            \usort($dedup, function ($a, $b) {
                return $a[0] <=> $b[0];
            });
            return \array_map(function ($p) {
                return $p[1];
            }, $dedup);
        };
        return function ($count) use ($input, $nub, $weightedChecksum) {
            $xs = $count === \count($input) ? $input : \array_slice($input, 0, $count);
            return $weightedChecksum($nub($xs));
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;

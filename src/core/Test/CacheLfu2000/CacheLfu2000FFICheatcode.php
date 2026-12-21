<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $opIsPut = [];
        $opK = [];
        $opV = [];
        for ($i = 0; $i < $size; $i++) {
            $opIsPut[$i] = ($i % 3 === 0);
            $opK[$i] = ($i * 29 + 7) % 180;
            $opV[$i] = ($i * 13 + 3) % 997;
        }
        return function ($count) use ($opIsPut, $opK, $opV) {
            $vals = [];
            $freqs = [];
            $buckets = [];
            $minFreq = 0;
            $sz = 0;
            $acc = 0;
            for ($i = 0; $i < $count; $i++) {
                $k = $opK[$i];
                if (!$opIsPut[$i]) {
                    if (!isset($vals[$k])) {
                        $acc = ($acc * 5 + 1) % 1000003;
                    } else {
                        $acc = ($acc * 5 + $vals[$k]) % 1000003;
                        $f = $freqs[$k];
                        unset($buckets[$f][$k]);
                        if (!$buckets[$f] && $f === $minFreq) {
                            $minFreq = $f + 1;
                        }
                        $f++;
                        $freqs[$k] = $f;
                        $buckets[$f][$k] = true;
                    }
                } else {
                    if (isset($vals[$k])) {
                        $vals[$k] = $opV[$i];
                        $f = $freqs[$k];
                        unset($buckets[$f][$k]);
                        if (!$buckets[$f] && $f === $minFreq) {
                            $minFreq = $f + 1;
                        }
                        $f++;
                        $freqs[$k] = $f;
                        $buckets[$f][$k] = true;
                    } else {
                        if ($sz >= 128) {
                            $victim = \array_key_first($buckets[$minFreq]);
                            unset($buckets[$minFreq][$victim], $vals[$victim], $freqs[$victim]);
                        } else {
                            $sz++;
                        }
                        $vals[$k] = $opV[$i];
                        $freqs[$k] = 1;
                        $buckets[1][$k] = true;
                        $minFreq = 1;
                    }
                }
            }
            return (($acc << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;

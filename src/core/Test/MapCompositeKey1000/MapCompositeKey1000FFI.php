<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $keys = [];
        for ($i = 0; $i < $size; $i++) {
            $keys[] = [($i * 19) % 97, 'tag_' . ($i % 29)];
        }
        return function ($count) use ($keys) {
            $slice = $count === \count($keys) ? $keys : \array_slice($keys, 0, $count);
            $m = [];
            foreach ($slice as $pair) {
                $a = $pair[0];
                $k = $a . "\0" . $pair[1];
                if (isset($m[$k])) {
                    $m[$k] = (object)['a' => $a, 'v' => $m[$k]->v + 1];
                } else {
                    $m[$k] = (object)['a' => $a, 'v' => 1];
                }
            }
            $delN = $count < 200 ? $count : 200;
            for ($i = 0; $i < $delN; $i++) {
                $k = $slice[$i][0] . "\0" . $slice[$i][1];
                if (isset($m[$k]) && ($m[$k]->v % 3) === 0) {
                    unset($m[$k]);
                }
            }
            $hitSum = \array_reduce($slice, function ($acc, $pair) use ($m) {
                $k = $pair[0] . "\0" . $pair[1];
                return isset($m[$k]) ? $acc + $m[$k]->v : $acc;
            }, 0);
            $foldSum = 0;
            foreach ($m as $entry) {
                $foldSum = ($foldSum + $entry->a * 7 + $entry->v) % 1000003;
            }
            return ($hitSum + $foldSum) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;

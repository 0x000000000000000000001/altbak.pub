<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        $step = function ($n, $st) {
            if ($st['i'] >= $n) {
                return ['ok' => true, 'done' => true, 'val' => ($st['a'] * 7 + $st['b'] * 13) % 1000003];
            }
            if ($st['a'] < 0) {
                return ['ok' => false];
            }
            return [
                'ok' => true,
                'done' => false,
                'next' => [
                    'i' => $st['i'] + 1,
                    'a' => ($st['a'] + $st['b'] + $st['i']) % 1000003,
                    'b' => ($st['b'] * 3 + $st['a'] + 1) % 1000003,
                ],
            ];
        };
        return function ($count) use ($step) {
            $st = ['i' => 0, 'a' => 1, 'b' => 2];
            for (;;) {
                $r = $step($count, $st);
                if (!$r['ok']) {
                    return -1;
                }
                if ($r['done']) {
                    return $r['val'];
                }
                $st = $r['next'];
            }
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;

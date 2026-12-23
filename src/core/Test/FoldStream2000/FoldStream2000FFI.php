<?php
// FP-style native PHP implementation (composed CPS streams & existential fold); preparation is outside the timed action.

$makeAction = function ($size) {
    return function () {
        $range = function ($start, $end) {
            return function ($yield) use ($start, $end) {
                for ($i = $start; $i < $end; $i++) {
                    $yield($i);
                }
            };
        };

        $map = function ($s, $f) {
            return function ($yield) use ($s, $f) {
                $s(function ($a) use ($yield, $f) {
                    $yield($f($a));
                });
            };
        };

        $filter = function ($s, $pred) {
            return function ($yield) use ($s, $pred) {
                $s(function ($a) use ($yield, $pred) {
                    if ($pred($a)) {
                        $yield($a);
                    }
                });
            };
        };

        $mapMaybe = function ($s, $f) {
            return function ($yield) use ($s, $f) {
                $s(function ($a) use ($yield, $f) {
                    $b = $f($a);
                    if ($b !== null) {
                        $yield($b);
                    }
                });
            };
        };

        $mkFold = function ($step, $init, $extract) {
            return function ($s) use ($step, $init, $extract) {
                $st = $init;
                $s(function ($a) use (&$st, $step) {
                    $st = $step($st, $a);
                });
                return $extract($st);
            };
        };

        $combined = $mkFold(
            function ($st, $a) {
                $mm = $st->mm;
                if ($mm->empty) {
                    $nextMm = (object)['empty' => false, 'lo' => $a, 'hi' => $a];
                } else {
                    $lo = $a < $mm->lo ? $a : $mm->lo;
                    $hi = $a > $mm->hi ? $a : $mm->hi;
                    $nextMm = (object)['empty' => false, 'lo' => $lo, 'hi' => $hi];
                }
                return (object)[
                    'sum' => ($st->sum + $a) % 1000003,
                    'count' => $st->count + 1,
                    'w' => (object)[
                        'idx' => $st->w->idx + 1,
                        'acc' => ($st->w->acc + $a * (($st->w->idx % 17) + 1)) % 1000003,
                    ],
                    'mm' => $nextMm,
                ];
            },
            (object)[
                'sum' => 0,
                'count' => 0,
                'w' => (object)['idx' => 0, 'acc' => 0],
                'mm' => (object)['empty' => true, 'lo' => 0, 'hi' => 0],
            ],
            function ($st) {
                return ($st->sum + $st->count * 17 + $st->w->acc * 3 + ($st->mm->hi - $st->mm->lo)) % 1000003;
            }
        );

        return function ($length) use ($range, $map, $filter, $mapMaybe, $combined) {
            $acc = 0;
            for ($r = 0; $r < 40; $r++) {
                $seed = $acc;
                $s = $mapMaybe(
                    $filter(
                        $map($range(0, $length), function ($k) use ($seed) {
                            return ($k * 13 + $seed + 7) % 1009;
                        }),
                        function ($v) {
                            return ($v % 3) !== 0;
                        }
                    ),
                    function ($v) {
                        if (($v % 7) === 0) {
                            return null;
                        }
                        return ($v * 5 + 11) % 10007;
                    }
                );
                $res = $combined($s);
                $acc = ($acc + $res) % 1000003;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;

<?php
// FP-style native PHP implementation (open variant handler dispatch & immutable state); preparation is outside the timed action.

$makeAction = function ($size) {
    return function () {
        $mkAdd = function ($amount, $weight) {
            return (object)['tag' => 'add', 'amount' => $amount, 'weight' => $weight];
        };
        $mkMul = function ($factor, $offset) {
            return (object)['tag' => 'mul', 'factor' => $factor, 'offset' => $offset];
        };
        $mkClamp = function ($lo, $hi) {
            return (object)['tag' => 'clamp', 'lo' => $lo, 'hi' => $hi];
        };
        $mkShift = function ($k) {
            return (object)['tag' => 'shift', 'k' => $k];
        };
        $mkPair = function ($a, $b) {
            return (object)['tag' => 'pair', 'a' => $a, 'b' => $b];
        };
        $mkMaybeBoost = function ($present, $v) {
            return (object)['tag' => 'maybeBoost', 'present' => $present, 'v' => $v];
        };

        $match = function ($handlers, $ev) {
            return ($handlers->{$ev->tag})($ev);
        };

        $applyEvent = function ($st, $ev) use ($match) {
            $handlers = (object)[
                'add' => function ($e) use ($st) {
                    return (object)[
                        'total' => ($st->total + $e->amount * $e->weight) % 1000003,
                        'energy' => $st->energy,
                        'count' => $st->count + 1,
                    ];
                },
                'mul' => function ($e) use ($st) {
                    return (object)[
                        'total' => ($st->total * $e->factor + $e->offset) % 1000003,
                        'energy' => ($st->energy + $e->offset) % 1009,
                        'count' => $st->count,
                    ];
                },
                'clamp' => function ($e) use ($st) {
                    $t = $st->total;
                    if ($t < $e->lo) {
                        $t = $e->lo;
                    } elseif ($t > $e->hi) {
                        $t = $e->hi;
                    }
                    return (object)[
                        'total' => $t,
                        'energy' => $st->energy,
                        'count' => $st->count + 1,
                    ];
                },
                'shift' => function ($e) use ($st) {
                    return (object)[
                        'total' => ($st->total + $e->k * 7 + $st->energy) % 1000003,
                        'energy' => ($st->energy + $e->k) % 1009,
                        'count' => $st->count,
                    ];
                },
                'pair' => function ($e) use ($st) {
                    return (object)[
                        'total' => ($st->total + $e->a * 3 + $e->b * 5) % 1000003,
                        'energy' => ($st->energy + $e->a + $e->b) % 1009,
                        'count' => $st->count + 1,
                    ];
                },
                'maybeBoost' => function ($e) use ($st) {
                    if ($e->present) {
                        return (object)[
                            'total' => ($st->total + $e->v * 11) % 1000003,
                            'energy' => ($st->energy + $e->v) % 1009,
                            'count' => $st->count,
                        ];
                    }
                    return (object)[
                        'total' => $st->total,
                        'energy' => $st->energy,
                        'count' => $st->count + 1,
                    ];
                },
            ];
            return $match($handlers, $ev);
        };

        $scoreHandlers = (object)[
            'add' => function ($e) { return ($e->amount + $e->weight * 3) % 997; },
            'mul' => function ($e) { return ($e->factor * 13 + $e->offset) % 997; },
            'clamp' => function ($e) { return ($e->hi - $e->lo + 7) % 997; },
            'shift' => function ($e) { return ($e->k * 19 + 5) % 997; },
            'pair' => function ($e) { return ($e->a * 7 + $e->b * 11) % 997; },
            'maybeBoost' => function ($e) {
                return $e->present ? (($e->v * 23 + 1) % 997) : 13;
            },
        ];

        $scoreEvent = function ($ev) use ($match, $scoreHandlers) {
            return $match($scoreHandlers, $ev);
        };

        $mkStepEvent = function ($i, $seed) use ($mkAdd, $mkMul, $mkClamp, $mkShift, $mkPair, $mkMaybeBoost) {
            switch ($i % 6) {
                case 0:
                    return $mkAdd((($i * 7 + $seed) % 97) + 1, ($i % 5) + 1);
                case 1:
                    return $mkMul(($i % 7) + 2, ($i * 3 + 11) % 89);
                case 2:
                    return $mkClamp(100, 500000);
                case 3:
                    return $mkShift(($i * 11 + 3) % 43);
                case 4:
                    return $mkPair(($i * 5 + 2) % 61, ($seed + $i) % 59);
                default:
                    if (($i % 12) === 5) {
                        return $mkMaybeBoost(false, 0);
                    }
                    return $mkMaybeBoost(true, ($i * 3 + 7) % 37);
            }
        };

        $tbl = [
            $mkAdd(17, 3),
            $mkMul(3, 19),
            $mkShift(11),
            $mkPair(23, 29),
            $mkMaybeBoost(true, 13),
            $mkClamp(50, 400000),
            $mkMaybeBoost(false, 0),
            $mkAdd(31, 2),
        ];
        $st0 = (object)['total' => 42, 'energy' => 7, 'count' => 0];

        return function ($n) use ($tbl, $st0, $mkStepEvent, $applyEvent, $scoreEvent) {
            $st = $st0;
            $acc = 0;
            for ($i = 0; $i < $n; $i++) {
                $ev1 = $mkStepEvent($i, $st->total);
                $ev2 = $tbl[$i & 7];
                $st = $applyEvent($applyEvent($st, $ev1), $ev2);
                $acc = ($acc + $scoreEvent($ev1) + $scoreEvent($ev2) * 3) % 1000003;
            }
            return ($acc + $st->total + $st->energy * 3 + $st->count * 7) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;

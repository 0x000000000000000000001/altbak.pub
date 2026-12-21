<?php
// FP-style native PHP implementation (composed lenses, affines, traversals); preparation is outside the timed action.

$makeAction = function ($size) {
    return function () {
        $mkItem = function ($i) {
            $m = $i % 3;
            if ($m === 0) {
                $disc = (object)['tag' => 2, 'val' => 10 + $i];
            } elseif ($m === 1) {
                $disc = (object)['tag' => 3, 'val' => 5 + $i];
            } else {
                $disc = (object)['tag' => 0, 'val' => 0];
            }
            return (object)[
                'sku' => 100 + $i,
                'qty' => ($i % 5) + 1,
                'price' => (object)[
                    'base' => 50 + $i * 17,
                    'tax' => ($i * 7 + 3) % 41,
                    'discount' => $disc,
                ],
            ];
        };

        $items0 = [];
        for ($i = 0; $i < 6; $i++) {
            $items0[] = $mkItem($i + 1);
        }
        $ord0 = (object)[
            'id' => 42,
            'meta' => (object)['region' => 7, 'priority' => 3],
            'hasPrimary' => true,
            'primary' => $mkItem(0),
            'items' => $items0,
        ];

        $composeLens = function ($outer, $inner) {
            return (object)[
                'get' => function ($s) use ($outer, $inner) {
                    return ($inner->get)(($outer->get)($s));
                },
                'set' => function ($s, $a) use ($outer, $inner) {
                    return ($outer->set)($s, ($inner->set)(($outer->get)($s), $a));
                },
            ];
        };

        $overLens = function ($l, $f, $s) {
            return ($l->set)($s, $f(($l->get)($s)));
        };

        $metaLens = (object)[
            'get' => function ($o) { return $o->meta; },
            'set' => function ($o, $m) {
                $next = clone $o;
                $next->meta = $m;
                return $next;
            },
        ];
        $priorityLens = (object)[
            'get' => function ($m) { return $m->priority; },
            'set' => function ($m, $v) {
                return (object)['region' => $m->region, 'priority' => $v];
            },
        ];
        $regionLens = (object)[
            'get' => function ($m) { return $m->region; },
            'set' => function ($m, $v) {
                return (object)['region' => $v, 'priority' => $m->priority];
            },
        ];
        $orderPriority = $composeLens($metaLens, $priorityLens);
        $orderRegion = $composeLens($metaLens, $regionLens);

        $primaryBase = (object)[
            'preview' => function ($o) {
                if (!$o->hasPrimary) {
                    return null;
                }
                return $o->primary->price->base;
            },
            'over' => function ($o, $f) {
                if (!$o->hasPrimary) {
                    return $o;
                }
                $p = $o->primary->price;
                $nextPrice = (object)['base' => $f($p->base), 'tax' => $p->tax, 'discount' => $p->discount];
                $nextPrimary = (object)['sku' => $o->primary->sku, 'qty' => $o->primary->qty, 'price' => $nextPrice];
                $next = clone $o;
                $next->primary = $nextPrimary;
                return $next;
            },
        ];

        $primaryFlat = (object)[
            'preview' => function ($o) {
                if (!$o->hasPrimary || $o->primary->price->discount->tag !== 2) {
                    return null;
                }
                return $o->primary->price->discount->val;
            },
            'over' => function ($o, $f) {
                if (!$o->hasPrimary || $o->primary->price->discount->tag !== 2) {
                    return $o;
                }
                $p = $o->primary->price;
                $nextDisc = (object)['tag' => 2, 'val' => $f($p->discount->val)];
                $nextPrice = (object)['base' => $p->base, 'tax' => $p->tax, 'discount' => $nextDisc];
                $nextPrimary = (object)['sku' => $o->primary->sku, 'qty' => $o->primary->qty, 'price' => $nextPrice];
                $next = clone $o;
                $next->primary = $nextPrimary;
                return $next;
            },
        ];

        $allItemBases = (object)[
            'over' => function ($o, $f) {
                $nextItems = [];
                foreach ($o->items as $it) {
                    $p = $it->price;
                    $nextItems[] = (object)[
                        'sku' => $it->sku,
                        'qty' => $it->qty,
                        'price' => (object)['base' => $f($p->base), 'tax' => $p->tax, 'discount' => $p->discount],
                    ];
                }
                $next = clone $o;
                $next->items = $nextItems;
                return $next;
            },
            'foldSum' => function ($o) {
                $sum = 0;
                foreach ($o->items as $it) {
                    $sum += $it->price->base;
                }
                return $sum;
            },
        ];

        $allItemTaxes = (object)[
            'traverseOk' => function ($o, $f) {
                $nextItems = [];
                foreach ($o->items as $it) {
                    $p = $it->price;
                    $v = $f($p->tax);
                    if ($v === null) {
                        return null;
                    }
                    $nextItems[] = (object)[
                        'sku' => $it->sku,
                        'qty' => $it->qty,
                        'price' => (object)['base' => $p->base, 'tax' => $v, 'discount' => $p->discount],
                    ];
                }
                $next = clone $o;
                $next->items = $nextItems;
                return $next;
            },
        ];

        $allItemQtys = (object)[
            'foldSum' => function ($o) {
                $sum = 0;
                foreach ($o->items as $it) {
                    $sum += $it->qty;
                }
                return $sum;
            },
        ];

        return function ($n) use (
            $ord0,
            $overLens,
            $orderPriority,
            $orderRegion,
            $primaryBase,
            $primaryFlat,
            $allItemBases,
            $allItemTaxes,
            $allItemQtys
        ) {
            $ord = $ord0;
            $acc = 0;
            for ($i = 0; $i < $n; $i++) {
                $idx = $i;
                $o1 = $overLens($orderPriority, function ($p) use ($idx) {
                    return ($p + $idx * 3 + 1) % 1009;
                }, $ord);
                $o2 = ($orderRegion->set)($o1, (($orderPriority->get)($o1) + $idx) % 97);
                $reg = ($orderRegion->get)($o2);
                $o3 = ($primaryBase->over)($o2, function ($b) use ($reg) {
                    return ($b + $reg + 7) % 1000003;
                });
                $o4 = ($primaryFlat->over)($o3, function ($d) {
                    return ($d + 5) % 251;
                });
                $flatVal = ($primaryFlat->preview)($o4) ?? 0;
                $o5 = ($allItemBases->over)($o4, function ($b) use ($flatVal) {
                    return ($b + $flatVal + 1) % 1000003;
                });
                $updated = ($allItemTaxes->traverseOk)($o5, function ($t) use ($idx) {
                    if (($idx % 16) === 15 && ($t % 5) === 0) {
                        return null;
                    }
                    return ($t + 1) % 503;
                });
                $o6 = $updated ?? $o5;
                $baseSum = ($allItemBases->foldSum)($o6);
                $qtySum = ($allItemQtys->foldSum)($o6);
                $pBase = ($primaryBase->preview)($o6) ?? 0;
                $prio = ($orderPriority->get)($o6);
                $acc = ($acc + $baseSum + $qtySum * 3 + $pBase + $prio + $flatVal) % 1000003;
                $ord = $o6;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;

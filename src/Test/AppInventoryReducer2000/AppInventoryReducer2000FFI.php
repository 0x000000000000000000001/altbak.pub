<?php
// FP-style native PHP implementation (persistent AVL ordered map); preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $ht = function ($t) {
            return $t === null ? 0 : $t->h;
        };
        $sz = function ($t) {
            return $t === null ? 0 : $t->sz;
        };
        $mk = function ($k, $v, $l, $r) use ($ht, $sz) {
            $hl = $ht($l);
            $hr = $ht($r);
            return (object)[
                'k' => $k,
                'v' => $v,
                'l' => $l,
                'r' => $r,
                'h' => 1 + ($hl > $hr ? $hl : $hr),
                'sz' => 1 + $sz($l) + $sz($r),
            ];
        };
        $rotR = function ($n) use ($mk) {
            $l = $n->l;
            return $mk($l->k, $l->v, $l->l, $mk($n->k, $n->v, $l->r, $n->r));
        };
        $rotL = function ($n) use ($mk) {
            $r = $n->r;
            return $mk($r->k, $r->v, $mk($n->k, $n->v, $n->l, $r->l), $r->r);
        };
        $bal = function ($k, $v, $l, $r) use ($ht, $mk, $rotR, $rotL) {
            $d = $ht($l) - $ht($r);
            if ($d > 1) {
                if ($ht($l->l) >= $ht($l->r)) {
                    return $rotR($mk($k, $v, $l, $r));
                }
                return $rotR($mk($k, $v, $rotL($l), $r));
            }
            if ($d < -1) {
                if ($ht($r->r) >= $ht($r->l)) {
                    return $rotL($mk($k, $v, $l, $r));
                }
                return $rotL($mk($k, $v, $l, $rotR($r)));
            }
            return $mk($k, $v, $l, $r);
        };
        $ins = null;
        $ins = function ($t, $k, $v) use (&$ins, $mk, $bal) {
            if ($t === null) {
                return $mk($k, $v, null, null);
            }
            if ($k < $t->k) {
                return $bal($t->k, $t->v, $ins($t->l, $k, $v), $t->r);
            }
            if ($k > $t->k) {
                return $bal($t->k, $t->v, $t->l, $ins($t->r, $k, $v));
            }
            return $mk($k, $v, $t->l, $t->r);
        };
        $lookup = function ($t, $k) {
            $c = $t;
            while ($c !== null) {
                if ($k < $c->k) {
                    $c = $c->l;
                } elseif ($k > $c->k) {
                    $c = $c->r;
                } else {
                    return $c->v;
                }
            }
            return null;
        };
        $mapTree = null;
        $mapTree = function ($t, $fn) use (&$mapTree) {
            if ($t === null) {
                return null;
            }
            return (object)[
                'k' => $t->k,
                'v' => $fn($t->v),
                'l' => $mapTree($t->l, $fn),
                'r' => $mapTree($t->r, $fn),
                'h' => $t->h,
                'sz' => $t->sz,
            ];
        };
        $foldStockHash = null;
        $foldStockHash = function ($t, $acc) use (&$foldStockHash) {
            if ($t === null) {
                return $acc;
            }
            $acc = $foldStockHash($t->l, $acc);
            $it = $t->v;
            $acc = ($acc * 7 + $it->qty * 3 + $it->reserved + $it->priceCents + $it->bin) % 1000003;
            return $foldStockHash($t->r, $acc);
        };

        $reduce = function ($st, $act) use ($ins, $lookup, $mapTree, $sz) {
            $tag = $act->tag;
            if ($tag === 0) {
                $item = (object)[
                    'sku' => $act->sku,
                    'name' => $act->name,
                    'qty' => 10,
                    'reserved' => 0,
                    'priceCents' => $act->priceCents,
                    'bin' => $act->bin,
                    'category' => $act->category,
                ];
                return (object)[
                    'items' => $ins($st->items, $act->sku, $item),
                    'revenue' => $st->revenue,
                    'audits' => $st->audits,
                ];
            }
            if ($tag === 1) {
                $it = $lookup($st->items, $act->sku);
                if ($it === null) {
                    return $st;
                }
                $it2 = (object)[
                    'sku' => $it->sku,
                    'name' => $it->name,
                    'qty' => $it->qty + $act->delta,
                    'reserved' => $it->reserved,
                    'priceCents' => $it->priceCents,
                    'bin' => $it->bin,
                    'category' => $it->category,
                ];
                return (object)[
                    'items' => $ins($st->items, $act->sku, $it2),
                    'revenue' => $st->revenue,
                    'audits' => $st->audits,
                ];
            }
            if ($tag === 2) {
                $it = $lookup($st->items, $act->sku);
                if ($it === null) {
                    return $st;
                }
                $avail = $it->qty - $it->reserved;
                $sold = $avail < $act->delta ? $avail : $act->delta;
                if ($sold <= 0) {
                    return $st;
                }
                $it2 = (object)[
                    'sku' => $it->sku,
                    'name' => $it->name,
                    'qty' => $it->qty - $sold,
                    'reserved' => $it->reserved,
                    'priceCents' => $it->priceCents,
                    'bin' => $it->bin,
                    'category' => $it->category,
                ];
                return (object)[
                    'items' => $ins($st->items, $act->sku, $it2),
                    'revenue' => ($st->revenue + $sold * $it->priceCents) % 1000003,
                    'audits' => $st->audits,
                ];
            }
            if ($tag === 3) {
                $it = $lookup($st->items, $act->sku);
                if ($it === null) {
                    return $st;
                }
                $avail = $it->qty - $it->reserved;
                $takeAmt = $avail < $act->delta ? $avail : $act->delta;
                $it2 = (object)[
                    'sku' => $it->sku,
                    'name' => $it->name,
                    'qty' => $it->qty,
                    'reserved' => $it->reserved + $takeAmt,
                    'priceCents' => $it->priceCents,
                    'bin' => $it->bin,
                    'category' => $it->category,
                ];
                return (object)[
                    'items' => $ins($st->items, $act->sku, $it2),
                    'revenue' => $st->revenue,
                    'audits' => $st->audits,
                ];
            }
            if ($tag === 4) {
                $it = $lookup($st->items, $act->sku);
                if ($it === null) {
                    return $st;
                }
                $rel = $it->reserved < $act->delta ? $it->reserved : $act->delta;
                $it2 = (object)[
                    'sku' => $it->sku,
                    'name' => $it->name,
                    'qty' => $it->qty,
                    'reserved' => $it->reserved - $rel,
                    'priceCents' => $it->priceCents,
                    'bin' => $it->bin,
                    'category' => $it->category,
                ];
                return (object)[
                    'items' => $ins($st->items, $act->sku, $it2),
                    'revenue' => $st->revenue,
                    'audits' => $st->audits,
                ];
            }
            if ($tag === 5) {
                $it = $lookup($st->items, $act->sku);
                if ($it === null) {
                    return $st;
                }
                $it2 = (object)[
                    'sku' => $it->sku,
                    'name' => $it->name,
                    'qty' => $it->qty,
                    'reserved' => $it->reserved,
                    'priceCents' => $act->newPrice,
                    'bin' => $it->bin,
                    'category' => $it->category,
                ];
                return (object)[
                    'items' => $ins($st->items, $act->sku, $it2),
                    'revenue' => $st->revenue,
                    'audits' => $st->audits,
                ];
            }
            if ($tag === 6) {
                $it = $lookup($st->items, $act->sku);
                if ($it === null) {
                    return $st;
                }
                $it2 = (object)[
                    'sku' => $it->sku,
                    'name' => $it->name,
                    'qty' => $it->qty,
                    'reserved' => $it->reserved,
                    'priceCents' => $it->priceCents,
                    'bin' => $act->newBin,
                    'category' => $it->category,
                ];
                return (object)[
                    'items' => $ins($st->items, $act->sku, $it2),
                    'revenue' => $st->revenue,
                    'audits' => $st->audits,
                ];
            }
            if ($tag === 7) {
                $it = $lookup($st->items, $act->sku);
                if ($it === null) {
                    return $st;
                }
                $it2 = (object)[
                    'sku' => $it->sku,
                    'name' => $act->newName,
                    'qty' => $it->qty,
                    'reserved' => $it->reserved,
                    'priceCents' => $it->priceCents,
                    'bin' => $it->bin,
                    'category' => $it->category,
                ];
                return (object)[
                    'items' => $ins($st->items, $act->sku, $it2),
                    'revenue' => $st->revenue,
                    'audits' => $st->audits,
                ];
            }
            if ($tag === 8) {
                $cat = $act->category;
                $mult = 100 - $act->pct;
                $newItems = $mapTree($st->items, function ($it) use ($cat, $mult) {
                    if ($it->category !== $cat) {
                        return $it;
                    }
                    $np = \intdiv($it->priceCents * $mult, 100);
                    if ($np < 10) {
                        $np = 10;
                    }
                    return (object)[
                        'sku' => $it->sku,
                        'name' => $it->name,
                        'qty' => $it->qty,
                        'reserved' => $it->reserved,
                        'priceCents' => $np,
                        'bin' => $it->bin,
                        'category' => $it->category,
                    ];
                });
                return (object)[
                    'items' => $newItems,
                    'revenue' => $st->revenue,
                    'audits' => $st->audits,
                ];
            }
            return (object)[
                'items' => $st->items,
                'revenue' => $st->revenue,
                'audits' => ($st->audits + $act->tagVal + $sz($st->items)) % 1000003,
            ];
        };

        $acts = [];
        for ($i = 0; $i < $size; $i++) {
            if ($i < 64) {
                $acts[] = (object)[
                    'tag' => 0,
                    'sku' => $i,
                    'name' => 'sku_' . $i,
                    'priceCents' => 100 + (($i * 37) % 900),
                    'category' => $i % 6,
                    'bin' => $i % 16,
                ];
            } else {
                $sku = ($i * 23 + 7) % 64;
                $m = $i % 10;
                if ($m === 0) {
                    $acts[] = (object)['tag' => 1, 'sku' => $sku, 'delta' => 1 + ($i % 12)];
                } elseif ($m === 1) {
                    $acts[] = (object)['tag' => 2, 'sku' => $sku, 'delta' => 1 + ($i % 7)];
                } elseif ($m === 2) {
                    $acts[] = (object)['tag' => 3, 'sku' => $sku, 'delta' => 1 + ($i % 5)];
                } elseif ($m === 3) {
                    $acts[] = (object)['tag' => 4, 'sku' => $sku, 'delta' => 1 + ($i % 4)];
                } elseif ($m === 4) {
                    $acts[] = (object)['tag' => 5, 'sku' => $sku, 'newPrice' => 120 + (($i * 19) % 800)];
                } elseif ($m === 5) {
                    $acts[] = (object)['tag' => 6, 'sku' => $sku, 'newBin' => ($i * 5) % 16];
                } elseif ($m === 6) {
                    $acts[] = (object)['tag' => 7, 'sku' => $sku, 'newName' => 'rn_' . ($i % 31)];
                } elseif ($m === 7) {
                    $acts[] = (object)['tag' => 2, 'sku' => $sku, 'delta' => 2];
                } elseif ($m === 8) {
                    if ($i % 40 === 8) {
                        $acts[] = (object)['tag' => 8, 'category' => $i % 6, 'pct' => 5];
                    } else {
                        $acts[] = (object)['tag' => 1, 'sku' => $sku, 'delta' => 3];
                    }
                } else {
                    $acts[] = (object)['tag' => 9, 'tagVal' => $i % 97];
                }
            }
        }

        return function ($count) use ($acts, $reduce, $foldStockHash) {
            $slice = ($count === \count($acts)) ? $acts : \array_slice($acts, 0, $count);
            $final = \array_reduce(
                $slice,
                $reduce,
                (object)['items' => null, 'revenue' => 0, 'audits' => 0]
            );
            $stockHash = $foldStockHash($final->items, 0);
            return ($final->revenue + $final->audits * 13 + $stockHash) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;

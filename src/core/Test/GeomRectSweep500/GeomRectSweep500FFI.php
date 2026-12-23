<?php
// FP-style native PHP implementation (merge sort and persistent segment tree); preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $mergeSort = null;
        $mergeSort = function ($xs) use (&$mergeSort) {
            $len = \count($xs);
            if ($len <= 1) {
                return $xs;
            }
            $mid = $len >> 1;
            $left = $mergeSort(\array_slice($xs, 0, $mid));
            $right = $mergeSort(\array_slice($xs, $mid));
            $out = [];
            $i = 0;
            $j = 0;
            $nl = \count($left);
            $nr = \count($right);
            while ($i < $nl && $j < $nr) {
                if ($left[$i]->x <= $right[$j]->x) {
                    $out[] = $left[$i++];
                } else {
                    $out[] = $right[$j++];
                }
            }
            while ($i < $nl) {
                $out[] = $left[$i++];
            }
            while ($j < $nr) {
                $out[] = $right[$j++];
            }
            return $out;
        };

        $segUpdate = null;
        $segUpdate = function ($node, $lo, $hi, $y1, $y2, $delta) use (&$segUpdate) {
            if ($y2 <= $lo || $hi <= $y1) {
                return $node;
            }
            $cnt = $node === null ? 0 : $node->cnt;
            $l = $node === null ? null : $node->l;
            $r = $node === null ? null : $node->r;
            if ($y1 <= $lo && $hi <= $y2) {
                $cnt += $delta;
            } else {
                $mid = ($lo + $hi) >> 1;
                $l = $segUpdate($l, $lo, $mid, $y1, $y2, $delta);
                $r = $segUpdate($r, $mid, $hi, $y1, $y2, $delta);
            }
            if ($cnt > 0) {
                $len = $hi - $lo;
            } elseif ($hi - $lo === 1) {
                $len = 0;
            } else {
                $len = ($l === null ? 0 : $l->len) + ($r === null ? 0 : $r->len);
            }
            if ($cnt === 0 && $len === 0 && $l === null && $r === null) {
                return null;
            }
            return (object)['cnt' => $cnt, 'len' => $len, 'l' => $l, 'r' => $r];
        };

        $n0 = $size > 0 ? (int)$size : 0;
        $events = [];
        for ($i = 0; $i < $n0; $i++) {
            $x1 = ($i * 37 + 11) % 420;
            $y1 = ($i * 53 + 7) % 420;
            $w = 10 + (($i * 19 + 3) % 70);
            $h = 10 + (($i * 23 + 5) % 70);
            $events[] = (object)['x' => $x1, 'y1' => $y1, 'y2' => $y1 + $h, 'delta' => 1];
            $events[] = (object)['x' => $x1 + $w, 'y1' => $y1, 'y2' => $y1 + $h, 'delta' => -1];
        }

        return function ($count) use ($events, $mergeSort, $segUpdate) {
            $total = \count($events);
            $m = $count <= 0 ? 0 : (int)$count * 2;
            if ($m > $total) {
                $m = $total;
            }
            $slice = $m === $total ? $events : \array_slice($events, 0, $m);
            $sorted = $mergeSort($slice);
            $st = \array_reduce(
                $sorted,
                function ($cur, $ev) use ($segUpdate) {
                    $active = $cur->tree === null ? 0 : $cur->tree->len;
                    $dx = $ev->x - $cur->prevX;
                    $area = ($cur->area + $dx * $active) % 1000003;
                    $tree = $segUpdate($cur->tree, 0, 500, $ev->y1, $ev->y2, $ev->delta);
                    return (object)['prevX' => $ev->x, 'area' => $area, 'tree' => $tree];
                },
                (object)['prevX' => 0, 'area' => 0, 'tree' => null]
            );
            return (($st->area << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;

<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $mkPair = function ($seed) {
            $txt = \array_map(
                function ($i) use ($seed) {
                    return 2 + (($i * 3 + $seed) % 4);
                },
                \range(0, 99)
            );
            $pat = \array_map(
                function ($j) use ($seed) {
                    if ($j === 65 || ($j % 11) === 0) {
                        return 0;
                    }
                    if (($j % 7) === 0) {
                        return 1;
                    }
                    $extra = (($seed % 3) === 0 && $j === 50) ? 1 : 0;
                    return 2 + (($j * 3 + $seed + $extra) % 4);
                },
                \range(0, 65)
            );
            return (object)['txt' => $txt, 'pat' => $pat];
        };

        $initStars = function ($pat) {
            $st = \array_reduce(
                $pat,
                function ($acc, $pc) {
                    $all = $acc->all && ($pc === 0);
                    $row = $acc->row;
                    $row[] = $all;
                    return (object)['all' => $all, 'row' => $row];
                },
                (object)['all' => true, 'row' => [true]]
            );
            return $st->row;
        };

        $nextRow = function ($tc, $pat, $prev) {
            $st = \array_reduce(
                \array_keys($pat),
                function ($acc, $idx) use ($tc, $pat, $prev) {
                    $pc = $pat[$idx];
                    if ($pc === 0) {
                        $ok = $prev[$idx + 1] || $acc->left;
                    } elseif ($pc === 1 || $pc === $tc) {
                        $ok = $prev[$idx];
                    } else {
                        $ok = false;
                    }
                    $row = $acc->row;
                    $row[] = $ok;
                    return (object)['left' => $ok, 'row' => $row];
                },
                (object)['left' => false, 'row' => [false]]
            );
            return $st->row;
        };

        $wildcardMatch = function ($text, $pat) use ($initStars, $nextRow) {
            $m = \count($pat);
            $initPrev = $initStars($pat);
            $finalPrev = \array_reduce(
                $text,
                function ($prev, $tc) use ($pat, $nextRow) {
                    return $nextRow($tc, $pat, $prev);
                },
                $initPrev
            );
            return $finalPrev[$m] ?? false;
        };

        $n = $size > 0 ? (int)$size : 0;
        $pairs = \array_map($mkPair, $n > 0 ? \range(0, $n - 1) : []);

        return function ($count) use ($pairs, $wildcardMatch) {
            $total = \count($pairs);
            $k = $count < 0 ? 0 : ($count > $total ? $total : (int)$count);
            $slice = $k === $total ? $pairs : \array_slice($pairs, 0, $k);
            $res = \array_reduce(
                $slice,
                function ($acc, $pair) use ($wildcardMatch) {
                    $bit = $wildcardMatch($pair->txt, $pair->pat) ? 1 : 0;
                    return ((($acc * 2 + $bit) << 32) >> 32);
                },
                0
            );
            return (($res << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;

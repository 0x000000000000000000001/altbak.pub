<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $mkCodes = function ($seed, $len) {
            return \array_map(
                function ($i) use ($seed) {
                    return 97 + (($i * $seed + 7) % 13);
                },
                $len > 0 ? \range(0, $len - 1) : []
            );
        };

        $nextRow = function ($i, $ca, $b, $prev) {
            $state = \array_reduce(
                \array_keys($b),
                function ($st, $idx) use ($ca, $b, $prev) {
                    $cb = $b[$idx];
                    $diag = $prev[$idx];
                    $up = $prev[$idx + 1];
                    $left = $st->left;
                    if ($ca === $cb) {
                        $cost = $diag;
                    } else {
                        $mn = $diag < $up ? $diag : $up;
                        if ($left < $mn) {
                            $mn = $left;
                        }
                        $cost = 1 + $mn;
                    }
                    $row = $st->row;
                    $row[] = $cost;
                    return (object)['left' => $cost, 'row' => $row];
                },
                (object)['left' => $i, 'row' => [$i]]
            );
            return $state->row;
        };

        $editDistance = function ($a, $b) use ($nextRow) {
            $n = \count($b);
            $initRow = \range(0, $n);
            $finalRow = \array_reduce(
                \array_keys($a),
                function ($prev, $idx) use ($a, $b, $nextRow) {
                    return $nextRow($idx + 1, $a[$idx], $b, $prev);
                },
                $initRow
            );
            return $finalRow[$n] ?? 0;
        };

        $len = $size > 0 ? (int)$size : 0;
        $a = $mkCodes(5, $len);
        $b = $mkCodes(9, $len);
        $c = $mkCodes(11, $len);

        return function ($count) use ($a, $b, $c, $editDistance) {
            $total = \count($a);
            $k = $count < 0 ? 0 : ($count > $total ? $total : (int)$count);
            $sa = $k === $total ? $a : \array_slice($a, 0, $k);
            $sb = $k === $total ? $b : \array_slice($b, 0, $k);
            $sc = $k === $total ? $c : \array_slice($c, 0, $k);
            $d1 = $editDistance($sa, $sb);
            $d2 = $editDistance($sb, $sc);
            $d3 = $editDistance($sa, $sc);
            $res = $d1 * 10000 + $d2 * 100 + $d3;
            return (($res << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;

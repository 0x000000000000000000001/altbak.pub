<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $indices = \range(0, 1023);
        $initGrid = \array_map(
            function ($i) {
                return (($i * 17 + 3) % 5) < 2 ? 1 : 0;
            },
            $indices
        );

        $stepGrid = function ($cur) use ($indices) {
            return \array_map(
                function ($idx) use ($cur) {
                    $y = $idx >> 5;
                    $x = $idx & 31;
                    $rowUp = (($y - 1) & 31) << 5;
                    $rowMid = $y << 5;
                    $rowDn = (($y + 1) & 31) << 5;
                    $xm = ($x - 1) & 31;
                    $xp = ($x + 1) & 31;
                    $nb = $cur[$rowUp + $xm]
                        + $cur[$rowUp + $x]
                        + $cur[$rowUp + $xp]
                        + $cur[$rowMid + $xm]
                        + $cur[$rowMid + $xp]
                        + $cur[$rowDn + $xm]
                        + $cur[$rowDn + $x]
                        + $cur[$rowDn + $xp];
                    $self = $cur[$idx];
                    return ($nb === 3 || ($self === 1 && $nb === 2)) ? 1 : 0;
                },
                $indices
            );
        };

        $sumGrid = function ($cur) use ($indices) {
            return \array_reduce(
                $indices,
                function ($acc, $i) use ($cur) {
                    return ($acc + $cur[$i] * ($i + 1)) % 1000003;
                },
                0
            );
        };

        $genLoop = null;
        $genLoop = function ($g, $maxG, $cur) use (&$genLoop, $stepGrid, $sumGrid) {
            if ($g >= $maxG) {
                return $sumGrid($cur);
            }
            return $genLoop($g + 1, $maxG, $stepGrid($cur));
        };

        return function ($gens) use ($initGrid, $genLoop) {
            $maxG = $gens > 0 ? (int)$gens : 0;
            $res = $genLoop(0, $maxG, $initGrid);
            return (($res << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;

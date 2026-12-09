<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $mod = function ($a, $b) {
            $r = $a % $b;
            return $r < 0 ? $r + $b : $r;
        };
        $runST = function ($f) {
            return $f();
        };
        $peekOr = function ($idx, &$arr) {
            return ($idx >= 0 && $idx < \count($arr)) ? $arr[$idx] : 0;
        };
        $poke = function ($idx, $val, &$arr) {
            if ($idx >= 0 && $idx < \count($arr)) {
                $arr[$idx] = $val;
            }
        };
        $absInt = function ($v) {
            return $v < 0 ? -$v : $v;
        };

        $blurCols = null;
        $blurCols = function ($x, $xEnd, $r0, $r1, $r2, &$src, &$dst) use (&$blurCols, $peekOr, $poke) {
            if ($x >= $xEnd) {
                return;
            }
            $p00 = $peekOr($r0 + $x - 1, $src);
            $p01 = $peekOr($r0 + $x, $src);
            $p02 = $peekOr($r0 + $x + 1, $src);
            $p10 = $peekOr($r1 + $x - 1, $src);
            $p11 = $peekOr($r1 + $x, $src);
            $p12 = $peekOr($r1 + $x + 1, $src);
            $p20 = $peekOr($r2 + $x - 1, $src);
            $p21 = $peekOr($r2 + $x, $src);
            $p22 = $peekOr($r2 + $x + 1, $src);
            $v = ($p00 + $p01 * 2 + $p02 + $p10 * 2 + $p11 * 4 + $p12 * 2 + $p20 + $p21 * 2 + $p22) >> 4;
            $poke($r1 + $x, $v, $dst);
            $blurCols($x + 1, $xEnd, $r0, $r1, $r2, $src, $dst);
        };

        $blurRows = null;
        $blurRows = function ($y, $yEnd, $sz, &$src, &$dst) use (&$blurRows, $blurCols) {
            if ($y >= $yEnd) {
                return;
            }
            $blurCols(1, $sz - 1, ($y - 1) * $sz, $y * $sz, ($y + 1) * $sz, $src, $dst);
            $blurRows($y + 1, $yEnd, $sz, $src, $dst);
        };

        $sobelCols = null;
        $sobelCols = function ($x, $xEnd, $r0, $r1, $r2, $acc, &$imgA) use (&$sobelCols, $peekOr, $absInt, $mod) {
            if ($x >= $xEnd) {
                return $acc;
            }
            $p00 = $peekOr($r0 + $x - 1, $imgA);
            $p01 = $peekOr($r0 + $x, $imgA);
            $p02 = $peekOr($r0 + $x + 1, $imgA);
            $p10 = $peekOr($r1 + $x - 1, $imgA);
            $p12 = $peekOr($r1 + $x + 1, $imgA);
            $p20 = $peekOr($r2 + $x - 1, $imgA);
            $p21 = $peekOr($r2 + $x, $imgA);
            $p22 = $peekOr($r2 + $x + 1, $imgA);
            $gx = ($p02 + $p12 * 2 + $p22) - ($p00 + $p10 * 2 + $p20);
            $gy = ($p20 + $p21 * 2 + $p22) - ($p00 + $p01 * 2 + $p02);
            $mag = $absInt($gx) + $absInt($gy);
            return $sobelCols($x + 1, $xEnd, $r0, $r1, $r2, $mod($acc * 3 + $mag, 1000003), $imgA);
        };

        $sobelRows = null;
        $sobelRows = function ($y, $yEnd, $sz, $acc, &$imgA) use (&$sobelRows, $sobelCols) {
            if ($y >= $yEnd) {
                return $acc;
            }
            $acc2 = $sobelCols(1, $sz - 1, ($y - 1) * $sz, $y * $sz, ($y + 1) * $sz, $acc, $imgA);
            return $sobelRows($y + 1, $yEnd, $sz, $acc2, $imgA);
        };

        $filterImage = function ($sz, $img) use ($runST, $blurRows, $sobelRows) {
            return $runST(function () use ($sz, $img, $blurRows, $sobelRows) {
                $src = $img;
                $blur = \array_fill(0, $sz * $sz, 0);
                $blurRows(1, $sz - 1, $sz, $src, $blur);
                return $sobelRows(1, $sz - 1, $sz, 0, $blur);
            });
        };

        $total = $size * $size;
        $img = [];
        for ($i = 0; $i < $total; $i++) {
            $img[] = $mod($i * 53 + 17, 256);
        }

        return function ($count) use ($img, $filterImage) {
            $ct = $count * $count;
            $slice = $ct === \count($img) ? $img : \array_slice($img, 0, $ct);
            return (($filterImage($count, $slice) << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;

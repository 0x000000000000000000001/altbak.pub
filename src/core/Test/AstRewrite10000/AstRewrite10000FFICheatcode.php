<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $srcT = [];
        $srcA = [];
        $srcB = [];
        $srcC = [];
        $srcN = 0;
        $build = function ($n, $seed) use (&$build, &$srcT, &$srcA, &$srcB, &$srcC, &$srcN) {
            $id = $srcN++;
            $srcT[$id] = 0;
            $srcA[$id] = -1;
            $srcB[$id] = -1;
            $srcC[$id] = -1;
            if ($n <= 1) {
                if ($seed % 3 === 0) {
                    $srcT[$id] = 1;
                    $srcA[$id] = $seed % 31;
                } else {
                    $srcT[$id] = 0;
                    $srcA[$id] = $seed % 7;
                }
                return $id;
            }
            if ($n === 2) {
                $srcT[$id] = 2;
                $srcA[$id] = $build(1, ($seed + 1) % 100003);
                return $id;
            }
            $r = $seed % 4;
            if ($r === 0) {
                $l = ($n - 1) >> 1;
                $srcT[$id] = 3;
                $srcA[$id] = $build($l, ($seed * 3 + 1) % 100003);
                $srcB[$id] = $build($n - 1 - $l, ($seed * 5 + 2) % 100003);
            } elseif ($r === 1) {
                $l = ($n - 1) >> 1;
                $srcT[$id] = 4;
                $srcA[$id] = $build($l, ($seed * 7 + 3) % 100003);
                $srcB[$id] = $build($n - 1 - $l, ($seed * 11 + 4) % 100003);
            } elseif ($r === 2) {
                $srcT[$id] = 2;
                $srcA[$id] = $build($n - 1, ($seed + 13) % 100003);
            } else {
                $a = \intdiv($n - 1, 3);
                $b = ($n - 1 - $a) >> 1;
                $srcT[$id] = 5;
                $srcA[$id] = $build($a, ($seed + 1) % 100003);
                $srcB[$id] = $build($b, ($seed + 2) % 100003);
                $srcC[$id] = $build($n - 1 - $a - $b, ($seed + 3) % 100003);
            }
            return $id;
        };
        $root = $build($size, 17);
        return function ($_count) use ($srcT, $srcA, $srcB, $srcC, $root) {
            $outT = [];
            $outA = [];
            $outB = [];
            $outC = [];
            $outN = 0;
            $rw = function ($id) use (&$rw, $srcT, $srcA, $srcB, $srcC, &$outT, &$outA, &$outB, &$outC, &$outN) {
                $t = $srcT[$id];
                if ($t === 0) {
                    $nid = $outN++;
                    $outT[$nid] = 0;
                    $outA[$nid] = $srcA[$id];
                    $outB[$nid] = -1;
                    $outC[$nid] = -1;
                    return $nid;
                }
                if ($t === 1) {
                    $nid = $outN++;
                    $outT[$nid] = 1;
                    $outA[$nid] = $srcA[$id] + 1;
                    $outB[$nid] = -1;
                    $outC[$nid] = -1;
                    return $nid;
                }
                if ($t === 2) {
                    $r = $rw($srcA[$id]);
                    $rt = $outT[$r];
                    if ($rt === 2) {
                        return $outA[$r];
                    }
                    if ($rt === 0) {
                        $nid = $outN++;
                        $outT[$nid] = 0;
                        $outA[$nid] = (10007 - $outA[$r]) % 10007;
                        $outB[$nid] = -1;
                        $outC[$nid] = -1;
                        return $nid;
                    }
                    $nid = $outN++;
                    $outT[$nid] = 2;
                    $outA[$nid] = $r;
                    $outB[$nid] = -1;
                    $outC[$nid] = -1;
                    return $nid;
                }
                if ($t === 3) {
                    $l = $rw($srcA[$id]);
                    $r = $rw($srcB[$id]);
                    $lt = $outT[$l];
                    $rt = $outT[$r];
                    if ($lt === 0 && $rt === 0) {
                        $nid = $outN++;
                        $outT[$nid] = 0;
                        $outA[$nid] = ($outA[$l] + $outA[$r]) % 10007;
                        $outB[$nid] = -1;
                        $outC[$nid] = -1;
                        return $nid;
                    }
                    if ($rt === 0 && $outA[$r] === 0) {
                        return $l;
                    }
                    if ($lt === 0 && $outA[$l] === 0) {
                        return $r;
                    }
                    $nid = $outN++;
                    $outT[$nid] = 3;
                    $outA[$nid] = $l;
                    $outB[$nid] = $r;
                    $outC[$nid] = -1;
                    return $nid;
                }
                if ($t === 4) {
                    $l = $rw($srcA[$id]);
                    $r = $rw($srcB[$id]);
                    $lt = $outT[$l];
                    $rt = $outT[$r];
                    if ($lt === 0 && $rt === 0) {
                        $nid = $outN++;
                        $outT[$nid] = 0;
                        $outA[$nid] = ($outA[$l] * $outA[$r]) % 10007;
                        $outB[$nid] = -1;
                        $outC[$nid] = -1;
                        return $nid;
                    }
                    if (($rt === 0 && $outA[$r] === 0) || ($lt === 0 && $outA[$l] === 0)) {
                        $nid = $outN++;
                        $outT[$nid] = 0;
                        $outA[$nid] = 0;
                        $outB[$nid] = -1;
                        $outC[$nid] = -1;
                        return $nid;
                    }
                    if ($rt === 0 && $outA[$r] === 1) {
                        return $l;
                    }
                    if ($lt === 0 && $outA[$l] === 1) {
                        return $r;
                    }
                    $nid = $outN++;
                    $outT[$nid] = 4;
                    $outA[$nid] = $l;
                    $outB[$nid] = $r;
                    $outC[$nid] = -1;
                    return $nid;
                }
                $c = $rw($srcA[$id]);
                if ($outT[$c] === 0) {
                    return $outA[$c] === 0 ? $rw($srcC[$id]) : $rw($srcB[$id]);
                }
                $tb = $rw($srcB[$id]);
                $fb = $rw($srcC[$id]);
                $nid = $outN++;
                $outT[$nid] = 5;
                $outA[$nid] = $c;
                $outB[$nid] = $tb;
                $outC[$nid] = $fb;
                return $nid;
            };
            $rwRoot = $rw($root);
            $h = function ($id) use (&$h, $outT, $outA, $outB, $outC) {
                switch ($outT[$id]) {
                    case 0:
                        return ($outA[$id] * 3 + 1) % 1000003;
                    case 1:
                        return ($outA[$id] * 5 + 2) % 1000003;
                    case 2:
                        return ($h($outA[$id]) * 7 + 3) % 1000003;
                    case 3:
                        return ($h($outA[$id]) * 11 + $h($outB[$id]) * 13 + 5) % 1000003;
                    case 4:
                        return ($h($outA[$id]) * 17 + $h($outB[$id]) * 19 + 7) % 1000003;
                    default:
                        return ($h($outA[$id]) * 23 + $h($outB[$id]) * 29 + $h($outC[$id]) * 31 + 11) % 1000003;
                }
            };
            return $h($rwRoot);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;

<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        // JVal representation: [tag, val]
        // tag: 0=null, 1=bool(0/1), 2=int, 3=str, 4=obj([keys, vals] sorted ascending by key)
        $makeObj = function ($variant, $i) {
            $tagStr = ($variant === 1 && $i % 6 === 0) ? 'new' : 'old';
            $ver = ($variant === 1 && $i % 4 === 0) ? 2 : 1;
            $metaKeys = ['tag', 'ver'];
            $metaVals = [[3, $tagStr], [2, $ver]];

            $keys = [];
            $vals = [];
            if ($variant === 1 && $i % 13 === 0) {
                $keys[] = 'extra';
                $vals[] = [2, $i + 1];
            }
            $flagAdd = ($i % 9 === 0) ? 1 : 0;
            $keys[] = 'flag';
            $vals[] = [1, (($i + $variant * $flagAdd) & 1) === 0 ? 1 : 0];
            $keys[] = 'id';
            $vals[] = [2, $i];
            if ($variant === 0 && $i % 11 === 0) {
                $keys[] = 'legacy';
                $vals[] = [0, 0];
            }
            $keys[] = 'meta';
            $vals[] = [4, [$metaKeys, $metaVals]];
            $scoreAdd = ($i % 5 === 0) ? 7 : 0;
            $keys[] = 'score';
            $vals[] = [2, ($i * 13 + $variant * $scoreAdd) % 500];
            return [$keys, $vals];
        };

        $lefts = [];
        $rights = [];
        for ($i = 0; $i < $size; $i++) {
            $lefts[$i] = $makeObj(0, $i);
            $rights[$i] = $makeObj(1, $i);
        }

        $jvalEq = null;
        $jvalEq = function ($a, $b) use (&$jvalEq) {
            $t = $a[0];
            if ($t !== $b[0]) {
                return false;
            }
            if ($t === 0) {
                return true;
            }
            if ($t <= 3) {
                return $a[1] === $b[1];
            }
            $ak = $a[1][0];
            $bk = $b[1][0];
            $n = \count($ak);
            if ($n !== \count($bk)) {
                return false;
            }
            $av = $a[1][1];
            $bv = $b[1][1];
            for ($i = 0; $i < $n; $i++) {
                if ($ak[$i] !== $bk[$i] || !$jvalEq($av[$i], $bv[$i])) {
                    return false;
                }
            }
            return true;
        };

        $lookupIdx = function ($keys, $n, $key) {
            $lo = 0;
            $hi = $n - 1;
            while ($lo <= $hi) {
                $mid = ($lo + $hi) >> 1;
                $cmp = \strcmp($keys[$mid], $key);
                if ($cmp === 0) {
                    return $mid;
                }
                if ($cmp < 0) {
                    $lo = $mid + 1;
                } else {
                    $hi = $mid - 1;
                }
            }
            return -1;
        };

        return function ($count) use ($lefts, $rights, $jvalEq, $lookupIdx) {
            // Flat patch pool arrays: tag (0=Add,1=Rem,2=Chg,3=Nest), vtag, viv, sub, nsub
            $pTag = [];
            $pVtag = [];
            $pViv = [];
            $pSub = [];
            $pNsub = [];
            $pLen = 0;

            $diffObj = null;
            $diffObj = function ($aObj, $bObj) use (
                &$diffObj,
                $jvalEq,
                $lookupIdx,
                &$pTag,
                &$pVtag,
                &$pViv,
                &$pSub,
                &$pNsub,
                &$pLen
            ) {
                $ak = $aObj[0];
                $av = $aObj[1];
                $an = \count($ak);
                $bk = $bObj[0];
                $bv = $bObj[1];
                $bn = \count($bk);

                $tTag = [];
                $tVtag = [];
                $tViv = [];
                $tSub = [];
                $tNsub = [];
                $nt = 0;

                for ($i = 0; $i < $an; $i++) {
                    $k = $ak[$i];
                    $bi = $lookupIdx($bk, $bn, $k);
                    if ($bi < 0) {
                        $tTag[$nt] = 1;
                        $tVtag[$nt] = 0;
                        $tViv[$nt] = 0;
                        $tSub[$nt] = 0;
                        $tNsub[$nt] = 0;
                        $nt++;
                    } else {
                        $va = $av[$i];
                        $vb = $bv[$bi];
                        if (!$jvalEq($va, $vb)) {
                            if ($va[0] === 4 && $vb[0] === 4) {
                                $res = $diffObj($va[1], $vb[1]);
                                if ($res[1] > 0) {
                                    $tTag[$nt] = 3;
                                    $tVtag[$nt] = 0;
                                    $tViv[$nt] = 0;
                                    $tSub[$nt] = $res[0];
                                    $tNsub[$nt] = $res[1];
                                    $nt++;
                                }
                            } else {
                                $tTag[$nt] = 2;
                                $tVtag[$nt] = $vb[0];
                                $tViv[$nt] = ($vb[0] === 1 || $vb[0] === 2) ? $vb[1] : 0;
                                $tSub[$nt] = 0;
                                $tNsub[$nt] = 0;
                                $nt++;
                            }
                        }
                    }
                }
                for ($i = 0; $i < $bn; $i++) {
                    if ($lookupIdx($ak, $an, $bk[$i]) < 0) {
                        $tTag[$nt] = 0;
                        $tVtag[$nt] = 0;
                        $tViv[$nt] = 0;
                        $tSub[$nt] = 0;
                        $tNsub[$nt] = 0;
                        $nt++;
                    }
                }
                $start = $pLen;
                for ($i = 0; $i < $nt; $i++) {
                    $pTag[$pLen] = $tTag[$i];
                    $pVtag[$pLen] = $tVtag[$i];
                    $pViv[$pLen] = $tViv[$i];
                    $pSub[$pLen] = $tSub[$i];
                    $pNsub[$pLen] = $tNsub[$i];
                    $pLen++;
                }
                return [$start, $nt];
            };

            $scorePatch = null;
            $scorePatch = function ($idx) use (&$scorePatch, &$pTag, &$pVtag, &$pViv, &$pSub, &$pNsub) {
                $t = $pTag[$idx];
                if ($t === 0) {
                    return 3;
                }
                if ($t === 1) {
                    return 5;
                }
                if ($t === 2) {
                    $vt = $pVtag[$idx];
                    if ($vt === 2) {
                        $r = $pViv[$idx] % 19;
                        if ($r < 0) {
                            $r += 19;
                        }
                        return 7 + $r;
                    }
                    if ($vt === 1) {
                        return $pViv[$idx] !== 0 ? 11 : 13;
                    }
                    return 17;
                }
                $acc = 1;
                $sub = $pSub[$idx];
                $end = $sub + $pNsub[$idx];
                for ($j = $sub; $j < $end; $j++) {
                    $acc = ($acc * 3 + $scorePatch($j)) % 1000003;
                }
                return $acc;
            };

            $total = 0;
            for ($i = 0; $i < $count; $i++) {
                $pLen = 0;
                $res = $diffObj($lefts[$i], $rights[$i]);
                $start = $res[0];
                $end = $start + $res[1];
                for ($k = $start; $k < $end; $k++) {
                    $total = ($total * 7 + $scorePatch($k)) % 1000003;
                }
            }
            return $total;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;

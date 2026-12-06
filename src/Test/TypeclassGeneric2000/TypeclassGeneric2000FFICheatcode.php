<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $tags = [];
        $as = [];
        $bs = [];
        $ss = [];
        $cs = [];
        for ($i = 0; $i < $size; $i++) {
            $t = $i % 6;
            $tags[$i] = $t;
            $as[$i] = $t === 2 ? $i * 7 : ($t >= 4 ? $i : 0);
            $bs[$i] = $t === 1 ? (($i & 1) === 0 ? 1 : 0) : 0;
            $ss[$i] = $t === 3 ? 'str_' . ($i % 31) : ($t === 4 ? 'p_' . ($i % 19) : ($t === 5 ? 'n_' . ($i % 23) : ''));
            $cs[$i] = $t === 5 ? $i * 3 : 0;
        }
        return function ($count) use ($tags, $as, $bs, $ss, $cs) {
            $acc = 0;
            $limit = $count - 1;
            for ($i = 0; $i < $limit; $i++) {
                $tx = $tags[$i];
                $c = $tx - $tags[$i + 1];
                if ($c === 0) {
                    if ($tx === 1) {
                        $c = $bs[$i] - $bs[$i + 1];
                    } elseif ($tx === 2) {
                        $c = $as[$i] - $as[$i + 1];
                    } elseif ($tx === 3) {
                        $c = \strcmp($ss[$i], $ss[$i + 1]);
                    } elseif ($tx === 4) {
                        $c = $as[$i] !== $as[$i + 1] ? ($as[$i] - $as[$i + 1]) : \strcmp($ss[$i], $ss[$i + 1]);
                    } elseif ($tx === 5) {
                        if ($as[$i] !== $as[$i + 1]) {
                            $c = $as[$i] - $as[$i + 1];
                        } else {
                            $sc = \strcmp($ss[$i], $ss[$i + 1]);
                            $c = $sc !== 0 ? $sc : ($cs[$i] - $cs[$i + 1]);
                        }
                    }
                }
                $eqBit = $c === 0 ? 1 : 0;
                $cmpBit = $c < 0 ? 2 : ($c === 0 ? 3 : 5);
                $showLen = 0;
                if (($i & 3) === 0) {
                    if ($tx === 0) {
                        $showLen = 5;
                    } elseif ($tx === 1) {
                        $showLen = $bs[$i] ? 12 : 13;
                    } elseif ($tx === 2) {
                        $showLen = \strlen('(GInt ' . $as[$i] . ')');
                    } elseif ($tx === 3) {
                        $showLen = 9 + \strlen($ss[$i]);
                    } elseif ($tx === 4) {
                        $showLen = \strlen('(GPair ' . $as[$i] . ' "' . $ss[$i] . '")');
                    } else {
                        $showLen = \strlen('(GNode ' . $as[$i] . ' "' . $ss[$i] . '" ' . $cs[$i] . ')');
                    }
                }
                $acc = ($acc + $eqBit + $cmpBit + $showLen) % 1000003;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;

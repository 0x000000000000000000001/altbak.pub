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

        $insertWord = null;
        $insertWord = function ($pos, $wlen, $word, $node, $nextNode, &$children, &$counts) use (&$insertWord, $peekOr, $poke) {
            if ($pos >= $wlen) {
                return $nextNode;
            }
            $ch = $peekOr($pos, $word);
            $slot = $node * 8 + $ch;
            $nxt = $peekOr($slot, $children);
            if ($nxt === -1) {
                $allocated = $nextNode;
                $poke($slot, $allocated, $children);
                $poke($allocated, 1, $counts);
                return $insertWord($pos + 1, $wlen, $word, $allocated, $nextNode + 1, $children, $counts);
            }
            $c = $peekOr($nxt, $counts);
            $poke($nxt, $c + 1, $counts);
            return $insertWord($pos + 1, $wlen, $word, $nxt, $nextNode, $children, $counts);
        };

        $scoreWord = null;
        $scoreWord = function ($pos, $wlen, $word, $node, $acc, &$children, &$counts) use (&$scoreWord, $peekOr) {
            if ($pos >= $wlen) {
                return $acc;
            }
            $ch = $peekOr($pos, $word);
            $nxt = $peekOr($node * 8 + $ch, $children);
            if ($nxt === -1) {
                return $acc;
            }
            $c = $peekOr($nxt, $counts);
            return $scoreWord($pos + 1, $wlen, $word, $nxt, $acc + $c, $children, $counts);
        };

        $trieScores = function ($words) use ($runST, $insertWord, $scoreWord, $mod) {
            return $runST(function () use ($words, $insertWord, $scoreWord, $mod) {
                $maxNodes = 6000;
                $children = \array_fill(0, $maxNodes * 8, -1);
                $counts = \array_fill(0, $maxNodes, 0);
                $nextNode = 1;
                foreach ($words as $w) {
                    $nextNode = $insertWord(0, \count($w), $w, 0, $nextNode, $children, $counts);
                }
                return \array_reduce($words, function ($acc, $w) use ($scoreWord, &$children, &$counts, $mod) {
                    $s = $scoreWord(0, \count($w), $w, 0, 0, $children, $counts);
                    return $mod($acc * 7 + $s, 1000003);
                }, 0);
            });
        };

        $words = [];
        for ($i = 0; $i < $size; $i++) {
            $wlen = 4 + $mod($i, 5);
            $w = [];
            for ($j = 0; $j < $wlen; $j++) {
                $w[] = $mod($i * ($j + 3) + $j * 5 + 1, 8);
            }
            $words[] = $w;
        }

        return function ($count) use ($words, $trieScores) {
            $slice = $count === \count($words) ? $words : \array_slice($words, 0, $count);
            return (($trieScores($slice) << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;

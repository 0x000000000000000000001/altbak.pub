<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $allPuzzles = [
            [
                5, 3, 0, 0, 7, 0, 0, 0, 0,
                6, 0, 0, 1, 9, 5, 0, 0, 0,
                0, 9, 8, 0, 0, 0, 0, 6, 0,
                8, 0, 0, 0, 6, 0, 0, 0, 3,
                4, 0, 0, 8, 0, 3, 0, 0, 1,
                7, 0, 0, 0, 2, 0, 0, 0, 6,
                0, 6, 0, 0, 0, 0, 2, 8, 0,
                0, 0, 0, 4, 1, 9, 0, 0, 5,
                0, 0, 0, 0, 8, 0, 0, 7, 9,
            ],
            [
                0, 0, 0, 2, 6, 0, 7, 0, 1,
                6, 8, 0, 0, 7, 0, 0, 9, 0,
                1, 9, 0, 0, 0, 4, 5, 0, 0,
                8, 2, 0, 1, 0, 0, 0, 4, 0,
                0, 0, 4, 6, 0, 2, 9, 0, 0,
                0, 5, 0, 0, 0, 3, 0, 2, 8,
                0, 0, 9, 3, 0, 0, 0, 7, 4,
                0, 4, 0, 0, 5, 0, 0, 3, 6,
                7, 0, 3, 0, 1, 8, 0, 0, 0,
            ],
            [
                0, 2, 0, 6, 0, 8, 0, 0, 0,
                5, 8, 0, 0, 0, 9, 7, 0, 0,
                0, 0, 0, 0, 4, 0, 0, 0, 0,
                3, 7, 0, 0, 0, 0, 5, 0, 0,
                6, 0, 0, 0, 0, 0, 0, 0, 4,
                0, 0, 8, 0, 0, 0, 0, 1, 3,
                0, 0, 0, 0, 2, 0, 0, 0, 0,
                0, 0, 9, 8, 0, 0, 0, 3, 6,
                0, 0, 0, 3, 0, 6, 0, 9, 0,
            ],
        ];
        $k0 = $size < 0 ? 0 : ($size > \count($allPuzzles) ? \count($allPuzzles) : (int)$size);
        $puzzles = \array_slice($allPuzzles, 0, $k0);

        $place = function ($st, $cell, $r, $c, $b, $d, $bit) {
            $board = $st->board;
            $rows = $st->rows;
            $cols = $st->cols;
            $boxes = $st->boxes;
            $board[$cell] = $d;
            $rows[$r] |= $bit;
            $cols[$c] |= $bit;
            $boxes[$b] |= $bit;
            return (object)['board' => $board, 'rows' => $rows, 'cols' => $cols, 'boxes' => $boxes];
        };

        $backtrack = null;
        $tryDigit = null;
        $tryDigit = function ($d, $cell, $r, $c, $b, $used, $pos, $numEmpty, $empties, $st) use (&$tryDigit, &$backtrack, $place) {
            if ($d > 9) {
                return null;
            }
            $bit = 1 << $d;
            if (($used & $bit) !== 0) {
                return $tryDigit($d + 1, $cell, $r, $c, $b, $used, $pos, $numEmpty, $empties, $st);
            }
            $solved = $backtrack($pos + 1, $numEmpty, $empties, $place($st, $cell, $r, $c, $b, $d, $bit));
            if ($solved !== null) {
                return $solved;
            }
            return $tryDigit($d + 1, $cell, $r, $c, $b, $used, $pos, $numEmpty, $empties, $st);
        };

        $backtrack = function ($pos, $numEmpty, $empties, $st) use (&$tryDigit) {
            if ($pos >= $numEmpty) {
                return $st->board;
            }
            $cell = $empties[$pos];
            $r = \intdiv($cell, 9);
            $c = $cell % 9;
            $b = \intdiv($r, 3) * 3 + \intdiv($c, 3);
            $used = $st->rows[$r] | $st->cols[$c] | $st->boxes[$b];
            return $tryDigit(1, $cell, $r, $c, $b, $used, $pos, $numEmpty, $empties, $st);
        };

        $solveSudoku = function ($puzzle) use ($place, $backtrack) {
            $zeros9 = \array_fill(0, 9, 0);
            $initState = (object)['board' => $puzzle, 'rows' => $zeros9, 'cols' => $zeros9, 'boxes' => $zeros9];
            $acc = \array_reduce(
                \range(0, 80),
                function ($cur, $idx) use ($puzzle, $place) {
                    $v = $puzzle[$idx];
                    if ($v === 0) {
                        $emp = $cur->empties;
                        $emp[] = $idx;
                        return (object)['st' => $cur->st, 'empties' => $emp];
                    }
                    $r = \intdiv($idx, 9);
                    $c = $idx % 9;
                    $b = \intdiv($r, 3) * 3 + \intdiv($c, 3);
                    return (object)[
                        'st' => $place($cur->st, $idx, $r, $c, $b, $v, 1 << $v),
                        'empties' => $cur->empties,
                    ];
                },
                (object)['st' => $initState, 'empties' => []]
            );
            $solved = $backtrack(0, \count($acc->empties), $acc->empties, $acc->st);
            $board = $solved !== null ? $solved : $puzzle;
            return \array_reduce(
                $board,
                function ($sum, $v) {
                    return ($sum * 11 + $v) % 1000003;
                },
                0
            );
        };

        return function ($count) use ($puzzles, $solveSudoku) {
            $total = \count($puzzles);
            $k = $count < 0 ? 0 : ($count > $total ? $total : (int)$count);
            $slice = $k === $total ? $puzzles : \array_slice($puzzles, 0, $k);
            $res = \array_reduce(
                $slice,
                function ($acc, $p) use ($solveSudoku) {
                    return ($acc * 31 + $solveSudoku($p)) % 1000003;
                },
                0
            );
            return (($res << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;

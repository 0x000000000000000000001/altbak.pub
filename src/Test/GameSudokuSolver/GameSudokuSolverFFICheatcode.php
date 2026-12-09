<?php
// Imperative native PHP implementation; preparation is outside the timed action.

if (!\class_exists(M15Imp_Sudoku::class, false)) {
    final class M15Imp_Sudoku
    {
        public array $bd;
        public array $rows;
        public array $cols;
        public array $boxes;
        public array $emp;
        public int $nemp;

        public function __construct(array $puzzle)
        {
            $this->bd = $puzzle;
            $rows = [0, 0, 0, 0, 0, 0, 0, 0, 0];
            $cols = [0, 0, 0, 0, 0, 0, 0, 0, 0];
            $boxes = [0, 0, 0, 0, 0, 0, 0, 0, 0];
            $emp = [];
            $nemp = 0;
            for ($i = 0; $i < 81; $i++) {
                $v = $puzzle[$i];
                if ($v === 0) {
                    $emp[$nemp++] = $i;
                } else {
                    $r = \intdiv($i, 9);
                    $c = $i % 9;
                    $b = \intdiv($r, 3) * 3 + \intdiv($c, 3);
                    $bit = 1 << $v;
                    $rows[$r] |= $bit;
                    $cols[$c] |= $bit;
                    $boxes[$b] |= $bit;
                }
            }
            $this->rows = $rows;
            $this->cols = $cols;
            $this->boxes = $boxes;
            $this->emp = $emp;
            $this->nemp = $nemp;
        }

        public function bt(int $pos): bool
        {
            if ($pos >= $this->nemp) {
                return true;
            }
            $cell = $this->emp[$pos];
            $r = \intdiv($cell, 9);
            $c = $cell % 9;
            $b = \intdiv($r, 3) * 3 + \intdiv($c, 3);
            $used = $this->rows[$r] | $this->cols[$c] | $this->boxes[$b];
            for ($d = 1; $d <= 9; $d++) {
                $bit = 1 << $d;
                if (($used & $bit) !== 0) {
                    continue;
                }
                $this->bd[$cell] = $d;
                $this->rows[$r] |= $bit;
                $this->cols[$c] |= $bit;
                $this->boxes[$b] |= $bit;
                if ($this->bt($pos + 1)) {
                    return true;
                }
                $this->bd[$cell] = 0;
                $this->rows[$r] &= ~$bit;
                $this->cols[$c] &= ~$bit;
                $this->boxes[$b] &= ~$bit;
            }
            return false;
        }
    }
}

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

        return function ($count) use ($puzzles, $k0) {
            $k = $count < 0 ? 0 : ($count > $k0 ? $k0 : (int)$count);
            $acc = 0;
            for ($p = 0; $p < $k; $p++) {
                $solver = new M15Imp_Sudoku($puzzles[$p]);
                $solver->bt(0);
                $bd = $solver->bd;
                $sc = 0;
                for ($i = 0; $i < 81; $i++) {
                    $sc = ($sc * 11 + $bd[$i]) % 1000003;
                }
                $acc = ($acc * 31 + $sc) % 1000003;
            }
            return (($acc << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;

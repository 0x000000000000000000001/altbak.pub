<?php
// Imperative native PHP implementation; preparation is outside the timed action.

if (!\class_exists(M02ImpArena::class, false)) {
    final class M02ImpArena {
        public array $tag = [];
        public array $val = [];
        public array $a = [];
        public array $b = [];
        public int $len = 0;

        private function mk(int $t, int $v, int $a, int $b): int {
            $id = $this->len++;
            $this->tag[$id] = $t;
            $this->val[$id] = $v;
            $this->a[$id] = $a;
            $this->b[$id] = $b;
            return $id;
        }

        private static function modP(int $x): int {
            $r = $x % 1000003;
            return $r < 0 ? $r + 1000003 : $r;
        }

        private static function pown(int $a, int $n): int {
            $acc = 1;
            while ($n > 0) {
                $r = ($acc * $a) % 1000003;
                $acc = $r < 0 ? $r + 1000003 : $r;
                $n--;
            }
            return $acc;
        }

        private function add(int $a, int $b): int {
            $ta = $this->tag[$a];
            $tb = $this->tag[$b];
            if ($ta === 0 && $tb === 0) {
                return $this->mk(0, self::modP($this->val[$a] + $this->val[$b]), 0, 0);
            }
            if ($ta === 0 && $this->val[$a] === 0) {
                return $b;
            }
            if ($tb === 0 && $this->val[$b] === 0) {
                return $a;
            }
            if ($tb === 0) {
                return $this->add($b, $a);
            }
            if ($ta === 0 && $tb === 2) {
                $ba = $this->a[$b];
                if ($this->tag[$ba] === 0) {
                    $c = $this->mk(0, self::modP($this->val[$a] + $this->val[$ba]), 0, 0);
                    return $this->add($c, $this->b[$b]);
                }
            }
            if ($tb === 2 && $this->tag[$this->a[$b]] === 0) {
                return $this->add($this->a[$b], $this->add($a, $this->b[$b]));
            }
            if ($ta === 2) {
                return $this->add($this->a[$a], $this->add($this->b[$a], $b));
            }
            return $this->mk(2, 0, $a, $b);
        }

        private function mul(int $a, int $b): int {
            $ta = $this->tag[$a];
            $tb = $this->tag[$b];
            if ($ta === 0 && $tb === 0) {
                return $this->mk(0, self::modP($this->val[$a] * $this->val[$b]), 0, 0);
            }
            if (($ta === 0 && $this->val[$a] === 0) || ($tb === 0 && $this->val[$b] === 0)) {
                return $this->mk(0, 0, 0, 0);
            }
            if ($ta === 0 && $this->val[$a] === 1) {
                return $b;
            }
            if ($tb === 0 && $this->val[$b] === 1) {
                return $a;
            }
            if ($tb === 0) {
                return $this->mul($b, $a);
            }
            if ($ta === 0 && $tb === 3) {
                $ba = $this->a[$b];
                if ($this->tag[$ba] === 0) {
                    $c = $this->mk(0, self::modP($this->val[$a] * $this->val[$ba]), 0, 0);
                    return $this->mul($c, $this->b[$b]);
                }
            }
            if ($tb === 3 && $this->tag[$this->a[$b]] === 0) {
                return $this->mul($this->a[$b], $this->mul($a, $this->b[$b]));
            }
            if ($ta === 3) {
                return $this->mul($this->a[$a], $this->mul($this->b[$a], $b));
            }
            return $this->mk(3, 0, $a, $b);
        }

        private function pow(int $a, int $b): int {
            $ta = $this->tag[$a];
            $tb = $this->tag[$b];
            if ($ta === 0 && $tb === 0) {
                return $this->mk(0, self::pown($this->val[$a], $this->val[$b]), 0, 0);
            }
            if ($tb === 0 && $this->val[$b] === 0) {
                return $this->mk(0, 1, 0, 0);
            }
            if ($tb === 0 && $this->val[$b] === 1) {
                return $a;
            }
            if ($ta === 0 && $this->val[$a] === 0) {
                return $this->mk(0, 0, 0, 0);
            }
            return $this->mk(4, 0, $a, $b);
        }

        private function ln(int $a): int {
            if ($this->tag[$a] === 0 && $this->val[$a] === 1) {
                return $this->mk(0, 0, 0, 0);
            }
            return $this->mk(5, 0, $a, 0);
        }

        private function deriv(int $x, int $id): int {
            $t = $this->tag[$id];
            if ($t === 0) {
                return $this->mk(0, 0, 0, 0);
            }
            if ($t === 1) {
                return $this->mk(0, $this->val[$id] === $x ? 1 : 0, 0, 0);
            }
            $ea = $this->a[$id];
            $eb = $this->b[$id];
            if ($t === 2) {
                return $this->add($this->deriv($x, $ea), $this->deriv($x, $eb));
            }
            if ($t === 3) {
                $db = $this->deriv($x, $eb);
                $da = $this->deriv($x, $ea);
                return $this->add($this->mul($ea, $db), $this->mul($eb, $da));
            }
            if ($t === 4) {
                $p1 = $this->pow($ea, $eb);
                $da = $this->deriv($x, $ea);
                $neg1 = $this->mk(0, -1, 0, 0);
                $t1 = $this->mul($this->mul($eb, $da), $this->pow($ea, $neg1));
                $db = $this->deriv($x, $eb);
                $t2 = $this->mul($this->ln($ea), $db);
                return $this->mul($p1, $this->add($t1, $t2));
            }
            $da = $this->deriv($x, $ea);
            $neg1 = $this->mk(0, -1, 0, 0);
            return $this->mul($da, $this->pow($ea, $neg1));
        }

        private function countNodes(int $id): int {
            $t = $this->tag[$id];
            if ($t <= 1) {
                return 1;
            }
            if ($t === 5) {
                return 1 + $this->countNodes($this->a[$id]);
            }
            return 1 + $this->countNodes($this->a[$id]) + $this->countNodes($this->b[$id]);
        }

        public function run(int $n): int {
            $this->len = 0;
            $v1 = $this->mk(1, 1, 0, 0);
            $v2 = $this->mk(1, 1, 0, 0);
            $e = $this->mk(4, 0, $v1, $v2);
            $acc = 0;
            for ($i = 0; $i < $n; $i++) {
                $e = $this->deriv(1, $e);
                $acc = ($acc * 31 + $this->countNodes($e)) % 1000003;
            }
            return $acc;
        }
    }
}

$makeAction = function ($size) {
    return function () use ($size) {
        $arena = new M02ImpArena();
        return function ($count) use ($arena) {
            return $arena->run($count);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;

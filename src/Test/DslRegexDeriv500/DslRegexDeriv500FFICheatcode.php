<?php
// Imperative native PHP implementation; preparation is outside the timed action.

if (!\class_exists(M09ImpArena::class, false)) {
    final class M09ImpArena {
        // Tags: 0=Empty, 1=Eps, 2=Lit, 3=Alt, 4=Seq, 5=Star
        public array $tag = [];
        public array $ch = [];
        public array $a = [];
        public array $b = [];
        public int $len = 0;

        private function mk(int $t, string $c, int $a, int $b): int {
            $id = $this->len++;
            $this->tag[$id] = $t;
            $this->ch[$id] = $c;
            $this->a[$id] = $a;
            $this->b[$id] = $b;
            return $id;
        }

        private function eq(int $x, int $y): bool {
            if ($x === $y) {
                return true;
            }
            $tx = $this->tag[$x];
            if ($tx !== $this->tag[$y]) {
                return false;
            }
            if ($tx <= 1) {
                return true;
            }
            if ($tx === 2) {
                return $this->ch[$x] === $this->ch[$y];
            }
            if ($tx === 5) {
                return $this->eq($this->a[$x], $this->a[$y]);
            }
            return $this->eq($this->a[$x], $this->a[$y]) && $this->eq($this->b[$x], $this->b[$y]);
        }

        private function nullable(int $id): bool {
            $t = $this->tag[$id];
            if ($t === 0 || $t === 2) {
                return false;
            }
            if ($t === 1 || $t === 5) {
                return true;
            }
            if ($t === 3) {
                return $this->nullable($this->a[$id]) || $this->nullable($this->b[$id]);
            }
            return $this->nullable($this->a[$id]) && $this->nullable($this->b[$id]);
        }

        private function alt(int $a, int $b): int {
            if ($this->tag[$a] === 0) {
                return $b;
            }
            if ($this->tag[$b] === 0) {
                return $a;
            }
            if ($this->eq($a, $b)) {
                return $a;
            }
            return $this->mk(3, '', $a, $b);
        }

        private function seq(int $a, int $b): int {
            $ta = $this->tag[$a];
            $tb = $this->tag[$b];
            if ($ta === 0 || $tb === 0) {
                return 0;
            }
            if ($ta === 1) {
                return $b;
            }
            if ($tb === 1) {
                return $a;
            }
            return $this->mk(4, '', $a, $b);
        }

        private function deriv(string $c, int $id): int {
            $t = $this->tag[$id];
            if ($t <= 1) {
                return 0;
            }
            if ($t === 2) {
                return $this->ch[$id] === $c ? 1 : 0;
            }
            if ($t === 3) {
                $da = $this->deriv($c, $this->a[$id]);
                $db = $this->deriv($c, $this->b[$id]);
                return $this->alt($da, $db);
            }
            if ($t === 4) {
                $ra = $this->a[$id];
                $rb = $this->b[$id];
                $da = $this->seq($this->deriv($c, $ra), $rb);
                if ($this->nullable($ra)) {
                    return $this->alt($da, $this->deriv($c, $rb));
                }
                return $da;
            }
            return $this->seq($this->deriv($c, $this->a[$id]), $id);
        }

        public function run(array $samples, int $count): int {
            $acc = 0;
            for ($i = 0; $i < $count; $i++) {
                $this->len = 0;
                $this->mk(0, '', 0, 0); // 0 = Empty
                $this->mk(1, '', 0, 0); // 1 = Eps
                $la = $this->mk(2, 'a', 0, 0);
                $lb = $this->mk(2, 'b', 0, 0);
                $ab = $this->mk(5, '', $this->mk(3, '', $la, $lb), 0);
                $p4 = $this->mk(4, '', $this->mk(2, 'b', 0, 0), $ab);
                $p3 = $this->mk(4, '', $this->mk(2, 'b', 0, 0), $p4);
                $p2 = $this->mk(4, '', $this->mk(2, 'a', 0, 0), $p3);
                $cur = $this->mk(4, '', $ab, $p2);
                $s = $samples[$i];
                $slen = \strlen($s);
                for ($j = 0; $j < $slen && $this->tag[$cur] !== 0; $j++) {
                    $cur = $this->deriv($s[$j], $cur);
                }
                if ($this->tag[$cur] !== 0 && $this->nullable($cur)) {
                    $acc = ($acc * 3 + 1) % 1000003;
                } else {
                    $acc = ($acc * 3) % 1000003;
                }
            }
            return $acc;
        }
    }
}

$makeAction = function ($size) {
    return function () use ($size) {
        $bodies = ['aababbaaba', 'bbbaabaaab', 'abababbbaa', 'aaaaaaaaab', 'bababababb'];
        $samples = [];
        for ($i = 0; $i < $size; $i++) {
            $body = $bodies[$i % 5];
            $samples[$i] = ($i % 2 === 0) ? ($body . 'ab') : ('ba' . $body);
        }
        $arena = new M09ImpArena();
        return function ($count) use ($samples, $arena) {
            return $arena->run($samples, $count);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;

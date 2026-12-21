-- | Fast 16/16 official Bend 2 `small`-scale parity & 1c zero-overhead suite.
-- | 100% standard PureScript (zero FFI, zero GPU APIs, zero pragmas).
module Scaling.Bend2.Small (main) where

import Prelude

import Effect (Effect)
import Scaling.Bend2.Bfs (runBfs)
import Scaling.Bend2.Common (benchCase)
import Scaling.Bend2.EditDist (runEditDist)
import Scaling.Bend2.GameOfLife (runGameOfLife)
import Scaling.Bend2.HashMap (runHashMap)
import Scaling.Bend2.KMeans (runKMeans)
import Scaling.Bend2.Lexer (runLexer)
import Scaling.Bend2.Mandelbrot (runMandelbrot)
import Scaling.Bend2.Merkle (runMerkle)
import Scaling.Bend2.NBody (runNBody)
import Scaling.Bend2.Queens (runQueens)
import Scaling.Bend2.Raytrace (runRaytrace)
import Scaling.Bend2.SymReg (runSymReg)
import Scaling.Bend2.Terrain (runTerrain)
import Scaling.Bend2.TreeBitonic (runTreeBitonic)
import Scaling.Bend2.TreeMatMul (runTreeMatMul)
import Scaling.Bend2.TreeRadix (runTreeRadix)

main :: Effect Unit
main = do
  benchCase "bfs/small" 200 (\_ -> runBfs 3)
  benchCase "editdist/small" 50 (\_ -> runEditDist 2)
  benchCase "gameoflife/small" 500 (\_ -> runGameOfLife 1 2)
  benchCase "hashmap/small" 200 (\_ -> runHashMap 1 64)
  benchCase "kmeans/small" 200 (\_ -> runKMeans 1 2 8)
  benchCase "lexer/small" 500 (\_ -> runLexer 5)
  benchCase "mandelbrot/small" 500 (\_ -> runMandelbrot 2 7)
  benchCase "merkle/small" 500 (\_ -> runMerkle 4 13)
  benchCase "nbody/small" 500 (\_ -> runNBody 1 10)
  benchCase "queens/small" 50 (\_ -> runQueens 12 8 4096)
  benchCase "raytrace/small" 200 (\_ -> runRaytrace 4 32)
  benchCase "symreg/small" 200 (\_ -> runSymReg 4 16 4)
  benchCase "terrain/small" 200 (\_ -> runTerrain 2 2)
  benchCase "tree-bitonic/small" 500 (\_ -> runTreeBitonic 6)
  benchCase "tree-matmul/small" 200 (\_ -> runTreeMatMul 3 2 3)
  benchCase "tree-radix/small" 500 (\_ -> runTreeRadix 6)

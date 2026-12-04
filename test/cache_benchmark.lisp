(setq data "abcdefghijklmnopqrstuvwxyz")
(setq n 0)
(setq ready 0)
(setq row 0)
(setq sum 0)

(interrupt
  (setq ch (in 0))
  (if (== ready 0)
      (if (== ch 0)
          (setq ready 1)
          (setq n (+ (* n 10) (- ch 48))))))

(ei)
(while (== ready 0))

(while (< row n)
  (setq i 0)
  (while (< i 26)
    (setq sum (+ sum (loadb (+ data i))))
    (setq i (+ i 1)))
  (setq row (+ row 1)))

(out 1 (% sum 256))
(print 10)

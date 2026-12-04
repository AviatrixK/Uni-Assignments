(ns practical-clj.core
  (:gen-class))

(def nums [5 2 8 1 9 4])
(def v [10 20 30])

(defn -main
  [& args]

  (prn "Sum of squared odd no.:"
       (->> nums
            (filter odd?)
            (map #(* % %))
            (reduce +)))
  
  (prn "First:" (first nums))
  (prn "Last:" (last nums))
  (prn "Count:" (count nums))
  (prn "Reverse:" (reverse nums))
  

  (prn "After conj:" (conj v 40))
  (prn "After assoc:" (assoc v 0 99))
  (prn "Original v unchanged:" v))

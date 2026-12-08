(ns app
  (:require [clojure.string :as str]
            [next.jdbc :as jdbc]
            [next.jdbc.result-set :as rs]
            [ring.adapter.jetty :refer [run-jetty]]
            [ring.middleware.params :refer [wrap-params]])
  (:import (java.time LocalDate)))   ; Java library (interop)

;; ---------- Database ----------
(def db (jdbc/get-datasource {:dbtype "sqlite" :dbname "sales.db"}))

(defn add-sale!
  "Writes one sale to the database, after checking the values."
  [item qty price]
  (when (or (str/blank? item) (not (pos? qty)) (not (pos? price)))
    (throw (ex-info "Item is required; qty and price must be above 0" {})))
  (jdbc/execute! db ["INSERT INTO sales (item, qty, price) VALUES (?, ?, ?)"
                     item qty price]))

(defn get-sales
  "Reads all sales from the database."
  []
  (jdbc/execute! db ["SELECT item, qty, price FROM sales"]
                 {:builder-fn rs/as-unqualified-lower-maps}))

(defn init-db! []
  (jdbc/execute! db ["DROP TABLE IF EXISTS sales"])
  (jdbc/execute! db ["CREATE TABLE sales (item TEXT, qty INTEGER, price REAL)"])
  (add-sale! "Pen" 10 15.0)
  (add-sale! "Notebook" 5 60.0)
  (add-sale! "Eraser" 8 5.0))

;; ---------- Data processing ----------
(defn with-total [sale]
  (assoc sale :total (* (:qty sale) (:price sale))))

(defn summary [sales]
  (let [rows    (map with-total sales)                 ; map
        big     (filter #(>= (:total %) 100) rows)     ; filter
        revenue (reduce + 0 (map :total rows))         ; reduce
        ;; transducer: filter and map combined in one pass
        names   (transduce (comp (filter #(>= (:total %) 100))
                                 (map :item))
                           conj [] rows)]
    (str "Report date: " (LocalDate/now) "\n"
         "Number of sales: " (count rows) "\n"
         "Total revenue: " revenue "\n"
         "Sales of 100 or more: " (count big) " " names "\n")))

;; ---------- Web endpoints (Ring) ----------
(defn respond [status body]
  {:status status
   :headers {"Content-Type" "text/plain; charset=utf-8"}
   :body body})

(defn handle-add [{:strs [item qty price]}]
  (try
    (add-sale! item (Integer/parseInt (str qty)) (Double/parseDouble (str price)))
    (respond 200 (str "Saved: " item))
    (catch NumberFormatException _
      (respond 400 "Error: qty and price must be numbers"))
    (catch clojure.lang.ExceptionInfo e
      (respond 400 (str "Error: " (ex-message e))))))

(defn handler [request]
  (try
    (case (:uri request)
      "/"        (respond 200 "Try /summary or /add?item=Bag&qty=2&price=500")
      "/summary" (respond 200 (summary (get-sales)))
      "/add"     (handle-add (:params request))
      (respond 404 "Page not found"))
    (catch java.sql.SQLException e
      (respond 500 (str "Database error: " (ex-message e))))))

;; ---------- Start ----------
(defn -main [& _]
  (try
    (init-db!)
    (println "Server running at http://localhost:3000")
    (run-jetty (wrap-params handler) {:port 3000 :join? true})
    (catch Exception e
      (println "Could not start:" (ex-message e)))))

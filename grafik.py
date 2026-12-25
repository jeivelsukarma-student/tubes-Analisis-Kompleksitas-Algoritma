import csv
import matplotlib.pyplot as plt

# membaca hasil pengukuran dari program Go (menu 2)
with open('hasil.csv') as f:
    baris = list(csv.DictReader(f))

n = [int(b['n']) for b in baris]
iteratif = [float(b['iteratif']) for b in baris]
rekursif = [float(b['rekursif']) for b in baris]

plt.figure(figsize=(10, 6))
plt.plot(n, iteratif, marker='o', label='Counting Sort Iteratif')
plt.plot(n, rekursif, marker='s', label='Counting Sort Rekursif')
plt.title('Perbandingan Waktu Eksekusi Counting Sort')
plt.xlabel('Jumlah Data')
plt.ylabel('Waktu Eksekusi (ms)')
plt.legend()
plt.grid(True)
plt.tight_layout()
plt.savefig('grafik_perbandingan.png')
plt.show()

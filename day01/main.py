from collections import Counter

c = Counter(int(line.strip()) for line in open('input.txt'))

nums = c.most_common()[-3:]

print(nums[0][0]* nums[1][0]*nums[2][0])

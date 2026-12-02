

def getPriorities(list):
    score = 0
    i = 0
    while i < len(list):
        first = list[i]
        second = list[i+1]
        third = list[i+2]
        all = isInAll(first,second,third)
        if all.isupper():
            score+=goUpper(all)
        else:
            score+=goLower(all)
        i+=3
    return score

def isInAll(s1,s2,s3):
    for i in s1:
        if i in s2:
            if i in s3:
                return i 

def goLower(letter):
    letters = 'abcdefghijklmnopqrstuvwxyz'
    compare = {}
    i = 1
    for s in letters:
        compare[s] = i
        i+=1
    return compare[letter]

def goUpper(letter):
    letters = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ'
    compare = {}
    i = 27
    for s in letters:
        compare[s] = i
        i+=1
    return compare[letter]


if __name__ == "__main__":
    with open('input.txt') as f:        
        lines = [s.strip() for s in f.readlines()]
    answer = getPriorities(lines)
    with open('output.txt', 'w') as outfile:
        outfile.write(str(answer))


def getPriorities(list):
    score = 0
    for s in list:
        half = int(len(s)/2)
        before = s[:half]
        after = s[half:]
        both = isInBoth(before,after)
        if both.isupper():
            score+=goUpper(both)
        else:
            score+=goLower(both)
    return score

def isInBoth(s1,s2):
    for s in s1:
        if s in s2:
            return s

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
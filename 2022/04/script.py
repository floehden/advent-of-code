

def getCount(list):
    count = 0
    for s in list:
        ranges = s.split(',')
        range1 = ranges[0].split('-')
        range2 = ranges[1].split('-')
        list1 = []
        list1.extend(range(int(range1[0]),int(range1[1])+1))
        string1 = ''.join(str(e) for e in list1)
        list2 = []
        list2.extend(range(int(range2[0]),int(range2[1])+1))
        string2 = ''.join(str(e) for e in list2)
        if string1 in string2 or string2 in string1:
            count+=1
    return count

if __name__ == "__main__":
    with open('input.txt') as f:        
        lines = [s.strip() for s in f.readlines()]
    answer = getCount(lines)
    print(answer)
    with open('output.txt', 'w') as outfile:
        outfile.write(str(answer))